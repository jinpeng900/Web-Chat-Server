package service

import (
	"context"
	"errors"
	"strings"

	"network-chat-go/internal/model"
	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/repository"
)

type FriendService struct {
	auth    *AuthService
	users   *repository.UserRepository
	friends *repository.FriendRepository
}

func NewFriendService(auth *AuthService, users *repository.UserRepository, friends *repository.FriendRepository) *FriendService {
	return &FriendService{auth: auth, users: users, friends: friends}
}

func (s *FriendService) SearchUsers(ctx context.Context, rawToken string, keyword string) ([]model.FriendUser, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	return s.friends.SearchUsers(ctx, current.ID, strings.TrimSpace(keyword), 20)
}

func (s *FriendService) ListFriends(ctx context.Context, rawToken string) ([]model.FriendUser, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	return s.friends.ListFriends(ctx, current.ID)
}

func (s *FriendService) GetFriend(ctx context.Context, rawToken string, friendID uint64) (*model.FriendUser, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	friend, err := s.friends.GetFriend(ctx, current.ID, friendID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrFriendNotFound
	}
	return friend, err
}

func (s *FriendService) SendRequest(ctx context.Context, rawToken string, toUserID uint64, message string) (uint64, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return 0, err
	}
	if current.ID == toUserID {
		return 0, apperror.ErrAddSelfFriend
	}
	if _, err := s.users.GetByID(ctx, toUserID); errors.Is(err, repository.ErrNotFound) {
		return 0, apperror.ErrUserNotFound
	} else if err != nil {
		return 0, err
	}
	isFriend, err := s.friends.IsFriend(ctx, current.ID, toUserID)
	if err != nil {
		return 0, err
	}
	if isFriend {
		return 0, apperror.ErrAlreadyFriend
	}
	if len(strings.TrimSpace(message)) > 255 {
		return 0, apperror.ErrBadRequest
	}
	return s.friends.CreateRequest(ctx, current.ID, toUserID, message)
}

func (s *FriendService) ListRequests(ctx context.Context, rawToken string, direction string) ([]model.FriendRequest, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	if direction != "sent" {
		direction = "received"
	}
	return s.friends.ListRequests(ctx, current.ID, direction)
}

func (s *FriendService) AcceptRequest(ctx context.Context, rawToken string, requestID uint64) error {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return err
	}
	if err := s.friends.AcceptRequest(ctx, requestID, current.ID); errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrFriendReqMissing
	} else if errors.Is(err, repository.ErrConflict) {
		return apperror.ErrFriendReqHandled
	} else if err != nil {
		return err
	}
	return nil
}

func (s *FriendService) RejectRequest(ctx context.Context, rawToken string, requestID uint64) error {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return err
	}
	if err := s.friends.RejectRequest(ctx, requestID, current.ID); errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrFriendReqMissing
	} else if err != nil {
		return err
	}
	return nil
}
