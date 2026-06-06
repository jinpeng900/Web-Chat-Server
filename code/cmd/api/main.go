package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"network-chat-go/internal/config"
	"network-chat-go/internal/db"
	"network-chat-go/internal/handler"
	"network-chat-go/internal/middleware"
	"network-chat-go/internal/realtime"
	"network-chat-go/internal/repository"
	"network-chat-go/internal/service"
)

func main() {
	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	database, err := db.OpenMySQL(cfg.MySQL)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer database.Close()

	redisClient, err := db.OpenRedis(context.Background(), cfg.Redis)
	if err != nil {
		log.Fatalf("open redis: %v", err)
	}
	defer redisClient.Close()

	userRepo := repository.NewUserRepository(database)
	friendRepo := repository.NewFriendRepository(database)
	chatRepo := repository.NewChatRepository(database)
	fileRepo := repository.NewFileRepository(database)
	groupRepo := repository.NewGroupRepository(database)
	onlineRepo := repository.NewOnlineRepository(redisClient, cfg.Redis.KeyPrefix, cfg.Redis.OnlineTTLSeconds)
	refreshInterval := time.Duration(cfg.Redis.OnlineTTLSeconds/2) * time.Second
	hub := realtime.NewHub(cfg.Server.NodeID, onlineRepo, refreshInterval)
	authService := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.ExpireSeconds)
	friendService := service.NewFriendService(authService, userRepo, friendRepo)
	groupService := service.NewGroupService(authService, friendRepo, groupRepo, hub, filepath.Clean(filepath.Join("..", "uploads", "groups")))
	chatService := service.NewChatService(authService, friendRepo, chatRepo, fileRepo, groupRepo, hub)
	fileService := service.NewFileService(authService, chatRepo, fileRepo, groupRepo, filepath.Clean(filepath.Join("..", "uploads")))
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(authService)
	friendHandler := handler.NewFriendHandler(friendService)
	groupHandler := handler.NewGroupHandler(groupService)
	chatHandler := handler.NewChatHandler(chatService)
	fileHandler := handler.NewFileHandler(fileService)
	wsHandler := handler.NewWSHandler(authService, hub)
	avatarHandler := handler.NewAvatarHandler(filepath.Clean(filepath.Join("..", "uploads", "avatar")), "/uploads/avatar")

	mux := http.NewServeMux()
	authHandler.RegisterRoutes(mux)
	userHandler.RegisterRoutes(mux)
	friendHandler.RegisterRoutes(mux)
	groupHandler.RegisterRoutes(mux)
	chatHandler.RegisterRoutes(mux)
	fileHandler.RegisterRoutes(mux)
	wsHandler.RegisterRoutes(mux)
	avatarHandler.RegisterRoutes(mux)
	registerStatic(mux)

	server := &http.Server{
		Addr:    cfg.Server.APIAddr,
		Handler: middleware.Recover(middleware.Logger(mux)),
	}

	log.Printf("api-server listening on http://%s", cfg.Server.APIAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("api-server: %v", err)
	}
}

func registerStatic(mux *http.ServeMux) {
	webDir := os.Getenv("CHAT_WEB_DIR")
	if webDir == "" {
		webDir = filepath.Clean(filepath.Join("..", "web"))
	}

	uploadDir := os.Getenv("CHAT_UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = filepath.Clean(filepath.Join("..", "uploads"))
	}

	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDir))))
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
}
