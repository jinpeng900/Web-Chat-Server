package handler

import (
	"net/http"

	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/service"
)

type UserHandler struct {
	auth *service.AuthService
}

func NewUserHandler(auth *service.AuthService) *UserHandler {
	return &UserHandler{auth: auth}
}

func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/users/me", h.Me)
	mux.HandleFunc("PUT /api/users/me", h.UpdateMe)
	mux.HandleFunc("DELETE /api/users/me/avatar", h.DeleteAvatar)
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, err := h.auth.CurrentUser(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]interface{}{
		"id":             user.ID,
		"username":       user.Username,
		"nickname":       user.Nickname,
		"avatar_url":     user.AvatarURL,
		"bio":            user.Bio,
		"last_online_at": user.LastOnlineAt,
	})
}

func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username  string `json:"username"`
		Nickname  string `json:"nickname"`
		Bio       string `json:"bio"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	user, err := h.auth.UpdateCurrentUser(r.Context(), r.Header.Get("Authorization"), req.Username, req.Nickname, req.Bio, req.AvatarURL)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"nickname":   user.Nickname,
		"avatar_url": user.AvatarURL,
		"bio":        user.Bio,
	})
}

func (h *UserHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	user, err := h.auth.DeleteCurrentAvatar(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"nickname":   user.Nickname,
		"avatar_url": user.AvatarURL,
		"bio":        user.Bio,
	})
}
