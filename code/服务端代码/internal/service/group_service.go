package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"mime/multipart"
	"path/filepath"
	"strings"

	"network-chat-go/internal/model"
	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/pkg/avatar"
	"network-chat-go/internal/repository"
)

type GroupService struct {
	auth       *AuthService
	friends    *repository.FriendRepository
	groups     *repository.GroupRepository
	notify     Notifier
	avatarRoot string
}

func NewGroupService(auth *AuthService, friends *repository.FriendRepository, groups *repository.GroupRepository, notify Notifier, avatarRoot string) *GroupService {
	return &GroupService{auth: auth, friends: friends, groups: groups, notify: notify, avatarRoot: avatarRoot}
}

func (s *GroupService) Create(ctx context.Context, rawToken string, name string, avatarURL string, notice string, memberIDs []uint64) (*model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	notice = strings.TrimSpace(notice)
	if name == "" || len([]rune(name)) > 128 || len([]rune(notice)) > 1024 {
		return nil, apperror.ErrBadRequest
	}
	members, err := s.filterFriends(ctx, current.ID, memberIDs)
	if err != nil {
		return nil, err
	}
	for i := 0; i < 8; i++ {
		groupNo, err := randomGroupNo()
		if err != nil {
			return nil, err
		}
		group, err := s.groups.Create(ctx, current.ID, groupNo, name, avatarURL, notice, members)
		if repository.IsDuplicateGroupNo(err) {
			continue
		}
		return group, mapGroupError(err)
	}
	return nil, apperror.ErrBadRequest
}

func (s *GroupService) List(ctx context.Context, rawToken string) ([]model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	return s.groups.ListByUser(ctx, current.ID)
}

func (s *GroupService) Search(ctx context.Context, rawToken string, keyword string) ([]model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || len([]rune(keyword)) > 128 {
		return []model.Group{}, nil
	}
	return s.groups.SearchByUser(ctx, current.ID, keyword, 30)
}

func (s *GroupService) Detail(ctx context.Context, rawToken string, groupID uint64) (*model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	group, err := s.groups.GetByID(ctx, groupID, current.ID)
	return group, mapGroupError(err)
}

func (s *GroupService) Update(ctx context.Context, rawToken string, groupID uint64, name string, avatarURL string, notice string) (*model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	notice = strings.TrimSpace(notice)
	if name == "" || len([]rune(name)) > 128 || len([]rune(notice)) > 1024 {
		return nil, apperror.ErrBadRequest
	}
	if err := s.requireOwner(ctx, groupID, current.ID); err != nil {
		return nil, err
	}
	if err := s.groups.Update(ctx, groupID, name, avatarURL, notice); err != nil {
		return nil, mapGroupError(err)
	}
	return s.groups.GetByID(ctx, groupID, current.ID)
}

func (s *GroupService) UploadAvatar(ctx context.Context, rawToken string, groupID uint64, file multipart.File, header *multipart.FileHeader) (*model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	if err := s.requireOwner(ctx, groupID, current.ID); err != nil {
		return nil, err
	}
	result, err := avatar.Save(file, header, filepath.Clean(s.avatarRoot), "/uploads/groups")
	if err != nil {
		return nil, err
	}
	if err := s.groups.UpdateAvatar(ctx, groupID, result.URL); err != nil {
		return nil, mapGroupError(err)
	}
	return s.groups.GetByID(ctx, groupID, current.ID)
}

func (s *GroupService) ListMembers(ctx context.Context, rawToken string, groupID uint64) ([]model.GroupMember, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	members, err := s.groups.ListMembers(ctx, groupID, current.ID)
	return members, mapGroupError(err)
}

func (s *GroupService) AddMembers(ctx context.Context, rawToken string, groupID uint64, userIDs []uint64) (*model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	if err := s.requireManager(ctx, groupID, current.ID); err != nil {
		return nil, err
	}
	members, err := s.filterFriends(ctx, current.ID, userIDs)
	if err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return s.groups.GetByID(ctx, groupID, current.ID)
	}
	if err := s.groups.AddMembers(ctx, groupID, members); err != nil {
		return nil, mapGroupError(err)
	}
	return s.groups.GetByID(ctx, groupID, current.ID)
}

func (s *GroupService) RemoveMember(ctx context.Context, rawToken string, groupID uint64, userID uint64) error {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return err
	}
	targetRole, err := s.groups.MemberRole(ctx, groupID, userID)
	if err != nil {
		return mapGroupError(err)
	}
	if userID == current.ID {
		return apperror.ErrBadRequest
	}
	if targetRole == 1 {
		return apperror.ErrGroupForbidden
	}
	if err := s.requireOwner(ctx, groupID, current.ID); err != nil {
		return err
	}
	group, err := s.groups.GetByID(ctx, groupID, current.ID)
	if err != nil {
		return mapGroupError(err)
	}
	if group.Status != 1 {
		return apperror.ErrGroupDismissed
	}
	members, _ := s.groups.ListMembers(ctx, groupID, current.ID)
	if err := s.groups.RemoveMember(ctx, groupID, userID); err != nil {
		return mapGroupError(err)
	}
	if s.notify != nil {
		event := map[string]interface{}{
			"group_id":        group.ID,
			"conversation_id": group.Conversation,
			"operator_id":     current.ID,
			"removed_user_id": userID,
		}
		notified := make(map[uint64]struct{}, len(members)+1)
		for _, member := range members {
			s.notify.Notify(member.UserID, "group_member_removed", event)
			notified[member.UserID] = struct{}{}
		}
		if _, ok := notified[userID]; !ok {
			s.notify.Notify(userID, "group_member_removed", event)
		}
	}
	return nil
}

func (s *GroupService) Quit(ctx context.Context, rawToken string, groupID uint64) error {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return err
	}
	role, err := s.groups.MemberRole(ctx, groupID, current.ID)
	if err != nil {
		return mapGroupError(err)
	}
	if role == 1 {
		return apperror.ErrGroupForbidden
	}
	return mapGroupError(s.groups.RemoveMember(ctx, groupID, current.ID))
}

func (s *GroupService) Dismiss(ctx context.Context, rawToken string, groupID uint64) (*model.Group, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	group, err := s.groups.Dismiss(ctx, groupID, current.ID)
	if err != nil {
		return nil, mapGroupError(err)
	}
	if s.notify != nil {
		members, err := s.groups.ListMembers(ctx, groupID, current.ID)
		if err == nil {
			for _, member := range members {
				if member.UserID == current.ID {
					continue
				}
				s.notify.Notify(member.UserID, "group_dismissed", map[string]interface{}{
					"group_id":        group.ID,
					"conversation_id": group.Conversation,
					"dismissed_at":    group.DismissedAt,
				})
			}
		}
	}
	return group, nil
}

func (s *GroupService) requireOwner(ctx context.Context, groupID uint64, userID uint64) error {
	role, err := s.groups.MemberRole(ctx, groupID, userID)
	if err != nil {
		return mapGroupError(err)
	}
	if role != 1 {
		return apperror.ErrGroupForbidden
	}
	return nil
}

func (s *GroupService) requireManager(ctx context.Context, groupID uint64, userID uint64) error {
	role, err := s.groups.MemberRole(ctx, groupID, userID)
	if err != nil {
		return mapGroupError(err)
	}
	if role != 1 && role != 2 {
		return apperror.ErrGroupForbidden
	}
	return nil
}

func (s *GroupService) filterFriends(ctx context.Context, ownerID uint64, ids []uint64) ([]uint64, error) {
	result := make([]uint64, 0, len(ids))
	seen := make(map[uint64]struct{})
	for _, id := range ids {
		if id == 0 || id == ownerID {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		ok, err := s.friends.IsFriend(ctx, ownerID, id)
		if err != nil {
			return nil, err
		}
		if ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	return result, nil
}

func mapGroupError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrGroupNotFound
	}
	return err
}

func randomGroupNo() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(90000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%08d", n.Int64()+10000000), nil
}
