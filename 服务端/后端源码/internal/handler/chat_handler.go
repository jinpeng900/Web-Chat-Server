package handler

import (
	"net/http"

	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/service"
)

type ChatHandler struct {
	chats *service.ChatService
}

func NewChatHandler(chats *service.ChatService) *ChatHandler {
	return &ChatHandler{chats: chats}
}

func (h *ChatHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/conversations", h.ListConversations)
	mux.HandleFunc("POST /api/conversations/private", h.OpenPrivateConversation)
	mux.HandleFunc("GET /api/conversations/{id}/messages", h.ListMessages)
	mux.HandleFunc("POST /api/conversations/{id}/messages", h.SendMessage)
	mux.HandleFunc("DELETE /api/conversations/{id}", h.DeleteConversation)
}

func (h *ChatHandler) ListConversations(w http.ResponseWriter, r *http.Request) {
	conversations, err := h.chats.ListConversations(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": conversations})
}

func (h *ChatHandler) OpenPrivateConversation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FriendID uint64 `json:"friend_id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.FriendID == 0 {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	conversation, err := h.chats.OpenPrivateConversation(r.Context(), r.Header.Get("Authorization"), req.FriendID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, conversation)
}

func (h *ChatHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	messages, err := h.chats.ListMessages(r.Context(), r.Header.Get("Authorization"), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": messages})
}

func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	var req struct {
		MessageType int    `json:"message_type"`
		Content     string `json:"content"`
		FileID      uint64 `json:"file_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	messageType := req.MessageType
	if messageType == 0 {
		messageType = 1
	}
	var message interface{}
	var err error
	if messageType == 1 {
		message, err = h.chats.SendTextMessage(r.Context(), r.Header.Get("Authorization"), id, req.Content)
	} else {
		message, err = h.chats.SendFileMessage(r.Context(), r.Header.Get("Authorization"), id, messageType, req.FileID)
	}
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, message)
}

func (h *ChatHandler) DeleteConversation(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	if err := h.chats.DeleteConversation(r.Context(), r.Header.Get("Authorization"), id); err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, nil)
}
