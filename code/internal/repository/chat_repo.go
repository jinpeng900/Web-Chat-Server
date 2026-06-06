package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"network-chat-go/internal/model"
)

type ChatRepository struct {
	db *sql.DB
}

func NewChatRepository(db *sql.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

func PrivateTargetID(a uint64, b uint64) uint64 {
	if a > b {
		a, b = b, a
	}
	return (a << 32) | b
}

func (r *ChatRepository) GetOrCreatePrivateConversation(ctx context.Context, userID uint64, friendID uint64) (uint64, error) {
	targetID := PrivateTargetID(userID, friendID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, sqlQuery("chat_private_conversation_upsert"), targetID); err != nil {
		return 0, err
	}

	var conversationID uint64
	if err := tx.QueryRowContext(ctx, sqlQuery("chat_private_conversation_id"), targetID).Scan(&conversationID); err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx, sqlQuery("chat_private_members_upsert"), conversationID, userID, conversationID, friendID); err != nil {
		return 0, err
	}

	return conversationID, tx.Commit()
}

func (r *ChatRepository) ListConversations(ctx context.Context, userID uint64) ([]model.Conversation, error) {
	rows, err := r.db.QueryContext(ctx, sqlQuery("chat_list_conversations"), userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conversations := make([]model.Conversation, 0)
	for rows.Next() {
		var item model.Conversation
		var peerID sql.NullInt64
		var username, nickname, avatarURL, bio sql.NullString
		var peerCreatedAt sql.NullTime
		var group model.Group
		var groupID sql.NullInt64
		var groupNo, groupName, groupAvatar, groupNotice sql.NullString
		var ownerID, memberCount sql.NullInt64
		var groupStatus sql.NullInt64
		var groupDismissedAt, groupCreatedAt, groupUpdatedAt sql.NullTime
		var lastMessage sql.NullString
		var lastMessageAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.Type, &lastMessageAt, &item.CreatedAt,
			&peerID, &username, &nickname, &avatarURL, &bio, &peerCreatedAt,
			&groupID, &groupNo, &groupName, &groupAvatar, &groupNotice, &ownerID, &groupStatus, &groupDismissedAt, &groupCreatedAt, &groupUpdatedAt,
			&memberCount,
			&lastMessage,
		); err != nil {
			return nil, err
		}
		if peerID.Valid {
			item.Peer.ID = uint64(peerID.Int64)
		}
		item.Peer.Username = username.String
		item.Peer.Nickname = nickname.String
		item.Peer.AvatarURL = avatarURL.String
		item.Peer.Bio = bio.String
		if peerCreatedAt.Valid {
			item.Peer.CreatedAt = peerCreatedAt.Time
		}
		if item.Type == 2 && groupID.Valid {
			group.ID = uint64(groupID.Int64)
			group.GroupNo = groupNo.String
			group.Name = groupName.String
			group.AvatarURL = groupAvatar.String
			group.Notice = groupNotice.String
			group.OwnerID = uint64(ownerID.Int64)
			group.Status = int(groupStatus.Int64)
			group.MemberCount = int(memberCount.Int64)
			group.Conversation = item.ID
			if groupDismissedAt.Valid {
				group.DismissedAt = &groupDismissedAt.Time
			}
			if groupCreatedAt.Valid {
				group.CreatedAt = groupCreatedAt.Time
			}
			if groupUpdatedAt.Valid {
				group.UpdatedAt = groupUpdatedAt.Time
			}
			item.Group = &group
		}
		item.LastMessage = lastMessage.String
		if lastMessageAt.Valid {
			item.LastMessageAt = &lastMessageAt.Time
		}
		conversations = append(conversations, item)
	}
	return conversations, rows.Err()
}

func (r *ChatRepository) ConversationType(ctx context.Context, conversationID uint64) (int, error) {
	var conversationType int
	err := r.db.QueryRowContext(ctx, sqlQuery("chat_conversation_type"), conversationID).Scan(&conversationType)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return conversationType, err
}

func (r *ChatRepository) IsConversationMember(ctx context.Context, conversationID uint64, userID uint64) (bool, error) {
	var id uint64
	err := r.db.QueryRowContext(ctx, sqlQuery("chat_is_conversation_member"), conversationID, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *ChatRepository) DeleteConversationForUser(ctx context.Context, conversationID uint64, userID uint64) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("chat_delete_conversation_for_user"), conversationID, userID)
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

func (r *ChatRepository) ConversationMemberIDs(ctx context.Context, conversationID uint64) ([]uint64, error) {
	rows, err := r.db.QueryContext(ctx, sqlQuery("chat_conversation_member_ids"), conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]uint64, 0)
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *ChatRepository) ListMessages(ctx context.Context, conversationID uint64, limit int) ([]model.Message, error) {
	rows, err := r.db.QueryContext(ctx, sqlQuery("chat_list_messages"), conversationID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reversed := make([]model.Message, 0)
	for rows.Next() {
		msg, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		reversed = append(reversed, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	messages := make([]model.Message, 0, len(reversed))
	for i := len(reversed) - 1; i >= 0; i-- {
		messages = append(messages, reversed[i])
	}
	return messages, nil
}

func (r *ChatRepository) CreateTextMessage(ctx context.Context, conversationID uint64, senderID uint64, text string) (*model.Message, error) {
	return r.createMessage(ctx, conversationID, senderID, 1, map[string]string{"text": text})
}

func (r *ChatRepository) CreateFileMessage(ctx context.Context, conversationID uint64, senderID uint64, messageType int, file *model.FileMeta) (*model.Message, error) {
	return r.createMessage(ctx, conversationID, senderID, messageType, file)
}

func (r *ChatRepository) createMessage(ctx context.Context, conversationID uint64, senderID uint64, messageType int, contentValue any) (*model.Message, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	content, err := json.Marshal(contentValue)
	if err != nil {
		return nil, err
	}

	result, err := tx.ExecContext(ctx, sqlQuery("chat_message_create"), senderID, messageType, string(content), conversationID)
	if err != nil {
		return nil, err
	}
	messageID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, sqlQuery("chat_conversation_update_last_message"), messageID, time.Now(), conversationID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetMessage(ctx, uint64(messageID))
}

func (r *ChatRepository) GetMessage(ctx context.Context, messageID uint64) (*model.Message, error) {
	row := r.db.QueryRowContext(ctx, sqlQuery("chat_message_get"), messageID)
	msg, err := scanMessage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &msg, err
}

func scanMessage(scanner interface {
	Scan(dest ...interface{}) error
}) (model.Message, error) {
	var msg model.Message
	var raw string
	var avatarURL, bio sql.NullString
	if err := scanner.Scan(
		&msg.ID, &msg.ConversationID, &msg.SenderID, &msg.MessageType, &raw, &msg.Status, &msg.CreatedAt,
		&msg.Sender.Username, &msg.Sender.Nickname, &avatarURL, &bio, &msg.Sender.CreatedAt,
	); err != nil {
		return msg, err
	}
	msg.Sender.ID = msg.SenderID
	msg.Sender.AvatarURL = avatarURL.String
	msg.Sender.Bio = bio.String
	if msg.MessageType == 1 {
		var content struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal([]byte(raw), &content); err == nil {
			msg.Content = content.Text
			return msg, nil
		}
	}
	var content any
	if err := json.Unmarshal([]byte(raw), &content); err == nil {
		msg.Content = content
	}
	return msg, nil
}
