package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"network-chat-go/internal/model"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, username string, passwordHash string, nickname string, avatarURL string) (*model.User, error) {
	result, err := r.db.ExecContext(ctx, sqlQuery("user_create"), username, passwordHash, nickname, nullString(avatarURL))
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, uint64(id))
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id uint64, username string, nickname string, bio string, avatarURL string) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("user_update_profile"), username, nickname, nullString(bio), nullString(avatarURL), id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) ClearAvatar(ctx context.Context, id uint64) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("user_clear_avatar"), id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	return r.scanOne(ctx, sqlQuery("user_get_by_username"), username)
}

func (r *UserRepository) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	return r.scanOne(ctx, sqlQuery("user_get_by_id"), id)
}

func (r *UserRepository) UpdatePassword(ctx context.Context, username string, passwordHash string) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("user_update_password"), passwordHash, username)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) scanOne(ctx context.Context, query string, args ...interface{}) (*model.User, error) {
	var user model.User
	var avatarURL sql.NullString
	var bio sql.NullString
	var lastOnline sql.NullTime

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Nickname,
		&avatarURL,
		&bio,
		&user.Status,
		&lastOnline,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	user.AvatarURL = avatarURL.String
	user.Bio = bio.String
	if lastOnline.Valid {
		user.LastOnlineAt = &lastOnline.Time
	}
	return &user, nil
}

func IsDuplicateUsername(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry") && strings.Contains(err.Error(), "username")
}

func nullString(value string) sql.NullString {
	value = strings.TrimSpace(value)
	return sql.NullString{String: value, Valid: value != ""}
}
