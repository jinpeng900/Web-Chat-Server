package db

import (
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"network-chat-go/internal/config"
)

func OpenMySQL(cfg config.MySQLConfig) (*sql.DB, error) {
	database, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, err
	}

	database.SetMaxOpenConns(cfg.MaxOpenConns)
	database.SetMaxIdleConns(cfg.MaxIdleConns)
	database.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeSeconds) * time.Second)

	if err := database.Ping(); err != nil {
		database.Close()
		return nil, err
	}
	return database, nil
}
