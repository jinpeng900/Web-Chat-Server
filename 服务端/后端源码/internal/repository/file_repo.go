package repository

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"network-chat-go/internal/model"
)

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(ctx context.Context, uploaderID uint64, meta model.FileMeta, storagePath string) (*model.FileMeta, error) {
	result, err := r.db.ExecContext(ctx, sqlQuery("file_create"), uploaderID, meta.OriginalName, storagePath, meta.URL, nullString(meta.ThumbURL), meta.MimeType, nullString(meta.FileExt),
		meta.Size, nullUint(meta.Width), nullUint(meta.Height), nullUint(meta.Duration), meta.ExpiresAt)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, uint64(id))
}

func (r *FileRepository) GetByID(ctx context.Context, id uint64) (*model.FileMeta, error) {
	var meta model.FileMeta
	var thumbURL, fileExt sql.NullString
	var width, height, duration sql.NullInt64
	var expiresAt sql.NullTime
	err := r.db.QueryRowContext(ctx, sqlQuery("file_get_by_id"), id).Scan(&meta.ID, &meta.OriginalName, &meta.URL, &thumbURL, &meta.MimeType, &fileExt, &meta.Size, &width, &height, &duration, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	meta.ThumbURL = thumbURL.String
	meta.FileExt = fileExt.String
	meta.FileType = fileTypeFromMime(meta.MimeType)
	if width.Valid {
		meta.Width = uint(width.Int64)
	}
	if height.Valid {
		meta.Height = uint(height.Int64)
	}
	if duration.Valid {
		meta.Duration = uint(duration.Int64)
	}
	if expiresAt.Valid {
		meta.ExpiresAt = &expiresAt.Time
	}
	return &meta, nil
}

func fileTypeFromMime(mimeType string) string {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return "image"
	case strings.HasPrefix(mimeType, "video/"):
		return "video"
	default:
		return "file"
	}
}

func nullUint(value uint) sql.NullInt64 {
	return sql.NullInt64{Int64: int64(value), Valid: value > 0}
}

func cleanExt(name string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
}

func defaultFileExpiresAt() *time.Time {
	t := time.Now().AddDate(0, 3, 0)
	return &t
}
