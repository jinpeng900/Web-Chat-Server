package handler

import (
	"net/http"
	"strconv"

	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/response"
	"network-chat-go/internal/service"
)

type FileHandler struct {
	files *service.FileService
}

func NewFileHandler(files *service.FileService) *FileHandler {
	return &FileHandler{files: files}
}

func (h *FileHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/files/upload", h.Upload)
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(200 << 20); err != nil {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	conversationID, err := strconv.ParseUint(r.FormValue("conversation_id"), 10, 64)
	if err != nil || conversationID == 0 {
		response.Error(w, apperror.ErrBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, apperror.ErrFileMissing)
		return
	}
	defer file.Close()

	meta, err := h.files.Upload(r.Context(), r.Header.Get("Authorization"), conversationID, r.FormValue("file_type"), file, header)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, meta)
}
