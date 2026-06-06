package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "golang.org/x/image/webp"

	"network-chat-go/internal/model"
	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/repository"
)

const (
	maxImageBytes = 10 << 20
	maxVideoBytes = 200 << 20
	maxFileBytes  = 50 << 20
)

type FileService struct {
	auth   *AuthService
	chats  *repository.ChatRepository
	files  *repository.FileRepository
	groups *repository.GroupRepository
	root   string
}

func NewFileService(auth *AuthService, chats *repository.ChatRepository, files *repository.FileRepository, groups *repository.GroupRepository, root string) *FileService {
	return &FileService{auth: auth, chats: chats, files: files, groups: groups, root: root}
}

func (s *FileService) Upload(ctx context.Context, rawToken string, conversationID uint64, fileType string, file multipart.File, header *multipart.FileHeader) (*model.FileMeta, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	ok, err := s.chats.IsConversationMember(ctx, conversationID, current.ID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperror.ErrBadRequest
	}
	if err := s.ensureConversationAcceptsUpload(ctx, conversationID, current.ID); err != nil {
		return nil, err
	}
	if header == nil || header.Size == 0 {
		return nil, apperror.ErrFileMissing
	}

	fileType = normalizeFileType(fileType, header)
	limit, err := maxBytes(fileType)
	if err != nil {
		return nil, err
	}
	if header.Size > limit {
		return nil, apperror.ErrFileTooLarge
	}

	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, apperror.ErrFileTooLarge
	}

	mimeType := detectMimeType(data, header.Filename)
	if !allowedFileType(fileType, mimeType, header.Filename) {
		return nil, apperror.ErrFileType
	}

	now := time.Now()
	dir := filepath.Join(s.root, storageFolder(fileType), now.Format("2006"), now.Format("01"), now.Format("02"))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	name, err := storageName(header.Filename)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return nil, err
	}

	rel := filepath.ToSlash(filepath.Join(storageFolder(fileType), now.Format("2006"), now.Format("01"), now.Format("02"), name))
	meta := model.FileMeta{
		FileType:     fileType,
		OriginalName: header.Filename,
		URL:          "/uploads/" + rel,
		MimeType:     mimeType,
		FileExt:      strings.TrimPrefix(strings.ToLower(filepath.Ext(header.Filename)), "."),
		Size:         uint64(len(data)),
		ExpiresAt:    expiresAt(),
	}
	if fileType == "image" {
		width, height := imageSize(data)
		meta.Width = uint(width)
		meta.Height = uint(height)
		meta.ThumbURL = meta.URL
	}

	return s.files.Create(ctx, current.ID, meta, path)
}

func (s *FileService) ensureConversationAcceptsUpload(ctx context.Context, conversationID uint64, userID uint64) error {
	conversationType, err := s.chats.ConversationType(ctx, conversationID)
	if err != nil {
		return apperror.ErrBadRequest
	}
	if conversationType != 2 {
		return nil
	}
	if s.groups == nil {
		return apperror.ErrBadRequest
	}
	ok, err := s.groups.CanSendToConversation(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return apperror.ErrGroupDismissed
	}
	return nil
}

func normalizeFileType(fileType string, header *multipart.FileHeader) string {
	switch fileType {
	case "image", "video", "file":
		return fileType
	}
	if header != nil {
		contentType := header.Header.Get("Content-Type")
		switch {
		case strings.HasPrefix(contentType, "image/"):
			return "image"
		case strings.HasPrefix(contentType, "video/"):
			return "video"
		}
	}
	return "file"
}

func maxBytes(fileType string) (int64, error) {
	switch fileType {
	case "image":
		return maxImageBytes, nil
	case "video":
		return maxVideoBytes, nil
	case "file":
		return maxFileBytes, nil
	default:
		return 0, apperror.ErrFileType
	}
}

func allowedFileType(fileType string, mimeType string, name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch fileType {
	case "image":
		return strings.HasPrefix(mimeType, "image/") && inExt(ext, ".jpg", ".jpeg", ".png", ".gif", ".webp")
	case "video":
		return strings.HasPrefix(mimeType, "video/") && inExt(ext, ".mp4", ".webm", ".mov")
	case "file":
		if inExt(ext, ".exe", ".sh", ".bat", ".cmd", ".php", ".js") {
			return false
		}
		return true
	default:
		return false
	}
}

func detectMimeType(data []byte, name string) string {
	mimeType := http.DetectContentType(data)
	if mimeType != "application/octet-stream" {
		return mimeType
	}

	switch strings.ToLower(filepath.Ext(name)) {
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".mov":
		return "video/quicktime"
	default:
		return mimeType
	}
}

func inExt(ext string, allowed ...string) bool {
	for _, item := range allowed {
		if ext == item {
			return true
		}
	}
	return false
}

func storageFolder(fileType string) string {
	switch fileType {
	case "image":
		return "images"
	case "video":
		return "videos"
	default:
		return "files"
	}
}

func storageName(original string) (string, error) {
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(original))
	if ext == "" {
		ext = ".bin"
	}
	return time.Now().Format("150405") + "_" + hex.EncodeToString(random[:]) + ext, nil
}

func imageSize(data []byte) (int, int) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func expiresAt() *time.Time {
	t := time.Now().AddDate(0, 3, 0)
	return &t
}
