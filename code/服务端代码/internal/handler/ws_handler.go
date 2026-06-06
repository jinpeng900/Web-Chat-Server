package handler

import (
	"net/http"

	"github.com/gorilla/websocket"

	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/realtime"
	"network-chat-go/internal/service"
)

type WSHandler struct {
	auth     *service.AuthService
	hub      *realtime.Hub
	upgrader websocket.Upgrader
}

func NewWSHandler(auth *service.AuthService, hub *realtime.Hub) *WSHandler {
	return &WSHandler{
		auth: auth,
		hub:  hub,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *WSHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /ws", h.Connect)
}

func (h *WSHandler) Connect(w http.ResponseWriter, r *http.Request) {
	user, err := h.auth.CurrentUser(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		response.Error(w, err)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := realtime.NewClient(h.hub, user.ID, conn)
	h.hub.Register(client)
	h.hub.Notify(user.ID, "connected", map[string]interface{}{
		"user_id": user.ID,
	})

	go client.WritePump()
	go client.ReadPump()
}
