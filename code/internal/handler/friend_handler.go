package handler

import (
	"net/http"
	"strconv"
	"strings"

	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/service"
)

type FriendHandler struct {
	friends *service.FriendService
}

func NewFriendHandler(friends *service.FriendService) *FriendHandler {
	return &FriendHandler{friends: friends}
}

func (h *FriendHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/users/search", h.SearchUsers)
	mux.HandleFunc("GET /api/friends", h.ListFriends)
	mux.HandleFunc("GET /api/friends/{id}", h.GetFriend)
	mux.HandleFunc("POST /api/friend-requests", h.SendRequest)
	mux.HandleFunc("GET /api/friend-requests", h.ListRequests)
	mux.HandleFunc("POST /api/friend-requests/{id}/accept", h.AcceptRequest)
	mux.HandleFunc("POST /api/friend-requests/{id}/reject", h.RejectRequest)
}

func (h *FriendHandler) GetFriend(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	friend, err := h.friends.GetFriend(r.Context(), r.Header.Get("Authorization"), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, friend)
}

func (h *FriendHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.friends.SearchUsers(r.Context(), r.Header.Get("Authorization"), r.URL.Query().Get("keyword"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": users})
}

func (h *FriendHandler) ListFriends(w http.ResponseWriter, r *http.Request) {
	friends, err := h.friends.ListFriends(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": friends})
}

func (h *FriendHandler) SendRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ToUserID uint64 `json:"to_user_id"`
		Message  string `json:"message"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ToUserID == 0 {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	id, err := h.friends.SendRequest(r.Context(), r.Header.Get("Authorization"), req.ToUserID, req.Message)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"request_id": id})
}

func (h *FriendHandler) ListRequests(w http.ResponseWriter, r *http.Request) {
	requests, err := h.friends.ListRequests(r.Context(), r.Header.Get("Authorization"), r.URL.Query().Get("type"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": requests})
}

func (h *FriendHandler) AcceptRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	if err := h.friends.AcceptRequest(r.Context(), r.Header.Get("Authorization"), id); err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, nil)
}

func (h *FriendHandler) RejectRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	if err := h.friends.RejectRequest(r.Context(), r.Header.Get("Authorization"), id); err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, nil)
}

func requestID(r *http.Request) (uint64, bool) {
	return requestUint(r, "id")
}

func requestUint(r *http.Request, name string) (uint64, bool) {
	raw := strings.TrimSpace(r.PathValue(name))
	id, err := strconv.ParseUint(raw, 10, 64)
	return id, err == nil && id > 0
}
