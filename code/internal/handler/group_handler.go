package handler

import (
	"net/http"

	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/avatar"
	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/service"
)

type GroupHandler struct {
	groups *service.GroupService
}

func NewGroupHandler(groups *service.GroupService) *GroupHandler {
	return &GroupHandler{groups: groups}
}

func (h *GroupHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/groups", h.Create)
	mux.HandleFunc("GET /api/groups", h.List)
	mux.HandleFunc("GET /api/groups/search", h.Search)
	mux.HandleFunc("GET /api/groups/{id}", h.Detail)
	mux.HandleFunc("PUT /api/groups/{id}", h.Update)
	mux.HandleFunc("POST /api/groups/{id}/avatar", h.UploadAvatar)
	mux.HandleFunc("GET /api/groups/{id}/members", h.ListMembers)
	mux.HandleFunc("POST /api/groups/{id}/members", h.AddMembers)
	mux.HandleFunc("DELETE /api/groups/{id}/members/{user_id}", h.RemoveMember)
	mux.HandleFunc("POST /api/groups/{id}/quit", h.Quit)
	mux.HandleFunc("POST /api/groups/{id}/dismiss", h.Dismiss)
}

func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string   `json:"name"`
		AvatarURL string   `json:"avatar_url"`
		Notice    string   `json:"notice"`
		MemberIDs []uint64 `json:"member_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	group, err := h.groups.Create(r.Context(), r.Header.Get("Authorization"), req.Name, req.AvatarURL, req.Notice, req.MemberIDs)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, group)
}

func (h *GroupHandler) List(w http.ResponseWriter, r *http.Request) {
	groups, err := h.groups.List(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": groups})
}

func (h *GroupHandler) Search(w http.ResponseWriter, r *http.Request) {
	groups, err := h.groups.Search(r.Context(), r.Header.Get("Authorization"), r.URL.Query().Get("keyword"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": groups})
}

func (h *GroupHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	group, err := h.groups.Detail(r.Context(), r.Header.Get("Authorization"), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, group)
}

func (h *GroupHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	var req struct {
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
		Notice    string `json:"notice"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	group, err := h.groups.Update(r.Context(), r.Header.Get("Authorization"), id, req.Name, req.AvatarURL, req.Notice)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, group)
}

func (h *GroupHandler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	if err := r.ParseMultipartForm(avatar.MaxUploadBytes); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	file, header, err := r.FormFile("avatar")
	if err != nil {
		response.Error(w, apperror.ErrFileMissing)
		return
	}
	defer file.Close()
	group, err := h.groups.UploadAvatar(r.Context(), r.Header.Get("Authorization"), id, file, header)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, group)
}

func (h *GroupHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	members, err := h.groups.ListMembers(r.Context(), r.Header.Get("Authorization"), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{"list": members})
}

func (h *GroupHandler) AddMembers(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	var req struct {
		UserIDs []uint64 `json:"user_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	group, err := h.groups.AddMembers(r.Context(), r.Header.Get("Authorization"), id, req.UserIDs)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, group)
}

func (h *GroupHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	userID, ok := requestUint(r, "user_id")
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	if err := h.groups.RemoveMember(r.Context(), r.Header.Get("Authorization"), id, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, nil)
}

func (h *GroupHandler) Quit(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	if err := h.groups.Quit(r.Context(), r.Header.Get("Authorization"), id); err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, nil)
}

func (h *GroupHandler) Dismiss(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(r)
	if !ok {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	group, err := h.groups.Dismiss(r.Context(), r.Header.Get("Authorization"), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]interface{}{
		"group_id":     group.ID,
		"dismissed":    group.Status == 2,
		"dismissed_at": group.DismissedAt,
	})
}
