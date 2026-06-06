package service

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"sync"
	"time"

	"network-chat-go/internal/model"
	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/password"
	"network-chat-go/internal/pkg/token"
	"network-chat-go/internal/repository"
)

type AuthService struct {
	users        *repository.UserRepository
	tokenSecret  string
	tokenTTL     int64
	resetMu      sync.Mutex
	resetCodes   map[string]resetCode
	resetCodeTTL time.Duration
}

type resetCode struct {
	Code      string
	ExpiresAt time.Time
}

type LoginResult struct {
	AccessToken string      `json:"access_token"`
	ExpiresIn   int64       `json:"expires_in"`
	User        UserPayload `json:"user"`
}

type UserPayload struct {
	ID        uint64 `json:"id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio,omitempty"`
}

func NewAuthService(users *repository.UserRepository, tokenSecret string, tokenTTL int64) *AuthService {
	return &AuthService{
		users:        users,
		tokenSecret:  tokenSecret,
		tokenTTL:     tokenTTL,
		resetCodes:   make(map[string]resetCode),
		resetCodeTTL: 10 * time.Minute,
	}
}

func (s *AuthService) Register(ctx context.Context, username string, plainPassword string, nickname string, avatarURL string) (*model.User, error) {
	username = strings.TrimSpace(username)
	nickname = strings.TrimSpace(nickname)
	avatarURL = strings.TrimSpace(avatarURL)

	if !validUsername(username) || len(plainPassword) < 6 || nickname == "" || !validAvatarURL(avatarURL) {
		return nil, apperror.ErrBadRequest
	}

	hash, err := password.Hash(plainPassword)
	if err != nil {
		return nil, err
	}

	user, err := s.users.Create(ctx, username, hash, nickname, avatarURL)
	if repository.IsDuplicateUsername(err) {
		return nil, apperror.ErrUsernameExists
	}
	return user, err
}

func (s *AuthService) UpdateCurrentUser(ctx context.Context, rawToken string, username string, nickname string, bio string, avatarURL string) (*model.User, error) {
	user, err := s.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}

	username = strings.TrimSpace(username)
	nickname = strings.TrimSpace(nickname)
	bio = strings.TrimSpace(bio)
	avatarURL = strings.TrimSpace(avatarURL)

	if !validUsername(username) || nickname == "" || len(nickname) > 64 || len(bio) > 255 || !validAvatarURL(avatarURL) {
		return nil, apperror.ErrBadRequest
	}

	if err := s.users.UpdateProfile(ctx, user.ID, username, nickname, bio, avatarURL); repository.IsDuplicateUsername(err) {
		return nil, apperror.ErrUsernameExists
	} else if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrUserNotFound
	} else if err != nil {
		return nil, err
	}
	return s.users.GetByID(ctx, user.ID)
}

func (s *AuthService) DeleteCurrentAvatar(ctx context.Context, rawToken string) (*model.User, error) {
	user, err := s.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	if err := s.users.ClearAvatar(ctx, user.ID); errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrUserNotFound
	} else if err != nil {
		return nil, err
	}
	return s.users.GetByID(ctx, user.ID)
}

func (s *AuthService) Login(ctx context.Context, username string, plainPassword string) (*LoginResult, error) {
	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if user.Status != 1 {
		return nil, apperror.ErrUserDisabled
	}
	if !password.Verify(plainPassword, user.PasswordHash) {
		return nil, apperror.ErrPasswordWrong
	}

	accessToken, err := token.Generate(user.ID, s.tokenSecret, s.tokenTTL)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken: accessToken,
		ExpiresIn:   s.tokenTTL,
		User:        toPayload(user),
	}, nil
}

func (s *AuthService) CurrentUser(ctx context.Context, rawToken string) (*model.User, error) {
	claims, err := token.Parse(token.Bearer(rawToken), s.tokenSecret)
	if err != nil {
		return nil, apperror.ErrInvalidToken
	}
	user, err := s.users.GetByID(ctx, claims.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrUserNotFound
	}
	return user, err
}

func (s *AuthService) RequestPasswordReset(ctx context.Context, username string) (string, error) {
	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(username))
	if errors.Is(err, repository.ErrNotFound) {
		return "", apperror.ErrUserNotFound
	}
	if err != nil {
		return "", err
	}

	code, err := randomCode()
	if err != nil {
		return "", err
	}

	s.resetMu.Lock()
	s.resetCodes[user.Username] = resetCode{
		Code:      code,
		ExpiresAt: time.Now().Add(s.resetCodeTTL),
	}
	s.resetMu.Unlock()

	return code, nil
}

func (s *AuthService) ResetPassword(ctx context.Context, username string, code string, newPassword string) error {
	username = strings.TrimSpace(username)
	if !validUsername(username) || strings.TrimSpace(code) == "" || len(newPassword) < 6 {
		return apperror.ErrBadRequest
	}

	s.resetMu.Lock()
	record, ok := s.resetCodes[username]
	if ok && (record.Code != code || time.Now().After(record.ExpiresAt)) {
		ok = false
	}
	if ok {
		delete(s.resetCodes, username)
	}
	s.resetMu.Unlock()

	if !ok {
		return apperror.ErrResetCodeInvalid
	}

	hash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(ctx, username, hash); errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrUserNotFound
	} else if err != nil {
		return err
	}
	return nil
}

func toPayload(user *model.User) UserPayload {
	return UserPayload{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		AvatarURL: user.AvatarURL,
		Bio:       user.Bio,
	}
}

func validUsername(username string) bool {
	if len(username) < 4 || len(username) > 32 {
		return false
	}
	for _, r := range username {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			continue
		}
		return false
	}
	return true
}

func validAvatarURL(avatarURL string) bool {
	return avatarURL == "" || strings.HasPrefix(avatarURL, "/uploads/avatar/")
}

func randomCode() (string, error) {
	buf := make([]byte, 5)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return strings.TrimRight(base32.StdEncoding.EncodeToString(buf), "=")[:6], nil
}
