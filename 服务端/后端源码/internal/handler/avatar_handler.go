package handler

import (
	"net/http"
	"path/filepath"

	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/avatar"
	"network-chat-go/internal/pkg/response"
)

type AvatarHandler struct {
	uploadDir    string
	publicPrefix string
}

func NewAvatarHandler(uploadDir string, publicPrefix string) *AvatarHandler {
	return &AvatarHandler{
		uploadDir:    uploadDir,
		publicPrefix: publicPrefix,
	}
}

func (h *AvatarHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/avatars/upload", h.Upload)
}

func (h *AvatarHandler) Upload(w http.ResponseWriter, r *http.Request) {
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

	result, err := avatar.Save(file, header, filepath.Clean(h.uploadDir), h.publicPrefix)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]interface{}{
		"avatar_url": result.URL,
		"width":      result.Width,
		"height":     result.Height,
	})
}
