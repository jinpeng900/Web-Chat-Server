package handler

import (
	"encoding/json"
	"net/http"

	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/register", h.Register)
	mux.HandleFunc("POST /api/login", h.Login)
	mux.HandleFunc("POST /api/password/forgot", h.ForgotPassword)
	mux.HandleFunc("POST /api/password/reset", h.ResetPassword)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username  string `json:"username"`
		Password  string `json:"password"`
		Nickname  string `json:"nickname"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}

	user, err := h.auth.Register(r.Context(), req.Username, req.Password, req.Nickname, req.AvatarURL)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]interface{}{
		"user_id":    user.ID,
		"username":   user.Username,
		"nickname":   user.Nickname,
		"avatar_url": user.AvatarURL,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}

	result, err := h.auth.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, result)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}

	code, err := h.auth.RequestPasswordReset(r.Context(), req.Username)
	if err != nil {
		response.Error(w, err)
		return
	}

	// Development response. Replace with SMS/email delivery before production.
	response.OK(w, map[string]interface{}{
		"reset_token_sent": true,
		"reset_code":       code,
	})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    string `json:"username"`
		ResetCode   string `json:"reset_code"`
		NewPassword string `json:"new_password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}

	if err := h.auth.ResetPassword(r.Context(), req.Username, req.ResetCode, req.NewPassword); err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, nil)
}

func decodeJSON(r *http.Request, target interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(target)
}
