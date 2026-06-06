package service

import (
	"context"
	"errors"
	"strings"

	"network-chat-go/internal/model"
	"network-chat-go/internal/pkg/apperror"
	"network-chat-go/internal/repository"
)

type ChatService struct {
	auth    *AuthService
	friends *repository.FriendRepository
	chats   *repository.ChatRepository
	files   *repository.FileRepository
	groups  *repository.GroupRepository
	notify  Notifier
}

type Notifier interface {
	Notify(userID uint64, eventType string, data interface{})
}

func NewChatService(auth *AuthService, friends *repository.FriendRepository, chats *repository.ChatRepository, files *repository.FileRepository, groups *repository.GroupRepository, notify Notifier) *ChatService {
	return &ChatService{auth: auth, friends: friends, chats: chats, files: files, groups: groups, notify: notify}
}

func (s *ChatService) OpenPrivateConversation(ctx context.Context, rawToken string, friendID uint64) (*model.Conversation, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	isFriend, err := s.friends.IsFriend(ctx, current.ID, friendID)
	if err != nil {
		return nil, err
	}
	if !isFriend {
		return nil, apperror.ErrFriendNotFound
	}
	conversationID, err := s.chats.GetOrCreatePrivateConversation(ctx, current.ID, friendID)
	if err != nil {
		return nil, err
	}
	conversations, err := s.chats.ListConversations(ctx, current.ID)
	if err != nil {
		return nil, err
	}
	for _, conversation := range conversations {
		if conversation.ID == conversationID {
			return &conversation, nil
		}
	}
	return &model.Conversation{ID: conversationID, Type: 1}, nil
}

func (s *ChatService) ListConversations(ctx context.Context, rawToken string) ([]model.Conversation, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	return s.chats.ListConversations(ctx, current.ID)
}

func (s *ChatService) ListMessages(ctx context.Context, rawToken string, conversationID uint64) ([]model.Message, error) {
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
	return s.chats.ListMessages(ctx, conversationID, 50)
}

func (s *ChatService) DeleteConversation(ctx context.Context, rawToken string, conversationID uint64) error {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return err
	}
	if err := s.chats.DeleteConversationForUser(ctx, conversationID, current.ID); errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrBadRequest
	} else if err != nil {
		return err
	}
	return nil
}

func (s *ChatService) SendTextMessage(ctx context.Context, rawToken string, conversationID uint64, content string) (*model.Message, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	content = strings.TrimSpace(content)
	if content == "" || len([]rune(content)) > 2000 {
		return nil, apperror.ErrBadRequest
	}
	if err := s.ensureCanSend(ctx, conversationID, current.ID); err != nil {
		return nil, err
	}
	msg, err := s.chats.CreateTextMessage(ctx, conversationID, current.ID, content)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrBadRequest
	}
	if err == nil {
		s.notifyConversationMembers(ctx, conversationID, current.ID, msg)
	}
	return msg, err
}

func (s *ChatService) SendFileMessage(ctx context.Context, rawToken string, conversationID uint64, messageType int, fileID uint64) (*model.Message, error) {
	current, err := s.auth.CurrentUser(ctx, rawToken)
	if err != nil {
		return nil, err
	}
	if messageType < 2 || messageType > 4 || fileID == 0 {
		return nil, apperror.ErrBadRequest
	}
	if err := s.ensureCanSend(ctx, conversationID, current.ID); err != nil {
		return nil, err
	}
	file, err := s.files.GetByID(ctx, fileID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrFileMissing
	}
	if err != nil {
		return nil, err
	}
	if !messageTypeMatchesFile(messageType, file.FileType) {
		return nil, apperror.ErrBadRequest
	}
	msg, err := s.chats.CreateFileMessage(ctx, conversationID, current.ID, messageType, file)
	if err == nil {
		s.notifyConversationMembers(ctx, conversationID, current.ID, msg)
	}
	return msg, err
}

func messageTypeMatchesFile(messageType int, fileType string) bool {
	return messageType == 2 && fileType == "image" || messageType == 3 && fileType == "video" || messageType == 4 && fileType == "file"
}

func (s *ChatService) ensureCanSend(ctx context.Context, conversationID uint64, userID uint64) error {
	ok, err := s.chats.IsConversationMember(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return apperror.ErrBadRequest
	}
	conversationType, err := s.chats.ConversationType(ctx, conversationID)
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrBadRequest
	}
	if err != nil {
		return err
	}
	if conversationType != 2 {
		return nil
	}
	if s.groups == nil {
		return apperror.ErrBadRequest
	}
	canSend, err := s.groups.CanSendToConversation(ctx, conversationID, userID)
	if err != nil {
		return err
	}
	if !canSend {
		return apperror.ErrGroupDismissed
	}
	return nil
}

func (s *ChatService) notifyConversationMembers(ctx context.Context, conversationID uint64, senderID uint64, msg *model.Message) {
	if s.notify == nil || msg == nil {
		return
	}
	memberIDs, err := s.chats.ConversationMemberIDs(ctx, conversationID)
	if err != nil {
		return
	}
	for _, memberID := range memberIDs {
		if memberID == senderID {
			continue
		}
		s.notify.Notify(memberID, "chat_message", msg)
	}
}
