package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"network-chat-go/internal/model"
)

type GroupRepository struct {
	db *sql.DB
}

func NewGroupRepository(db *sql.DB) *GroupRepository {
	return &GroupRepository{db: db}
}

func (r *GroupRepository) Create(ctx context.Context, ownerID uint64, groupNo string, name string, avatarURL string, notice string, memberIDs []uint64) (*model.Group, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, sqlQuery("group_create"), groupNo, name, nullString(avatarURL), nullString(notice), ownerID)
	if err != nil {
		return nil, err
	}
	groupID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, sqlQuery("group_member_owner_upsert"), groupID, ownerID); err != nil {
		return nil, err
	}
	for _, memberID := range uniqueIDs(memberIDs, ownerID) {
		if _, err := tx.ExecContext(ctx, sqlQuery("group_member_upsert"), groupID, memberID); err != nil {
			return nil, err
		}
	}

	result, err = tx.ExecContext(ctx, sqlQuery("group_conversation_create"), groupID)
	if err != nil {
		return nil, err
	}
	conversationID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, sqlQuery("group_conversation_members_from_group"), conversationID, groupID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, uint64(groupID), ownerID)
}

func (r *GroupRepository) ListByUser(ctx context.Context, userID uint64) ([]model.Group, error) {
	rows, err := r.db.QueryContext(ctx, sqlQuery("group_list_by_user"), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]model.Group, 0)
	for rows.Next() {
		group, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func (r *GroupRepository) SearchByUser(ctx context.Context, userID uint64, keyword string, limit int) ([]model.Group, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []model.Group{}, nil
	}
	pattern := "%" + keyword + "%"
	rows, err := r.db.QueryContext(ctx, sqlQuery("group_search_by_user"), userID, pattern, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]model.Group, 0)
	for rows.Next() {
		group, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func (r *GroupRepository) GetByID(ctx context.Context, groupID uint64, userID uint64) (*model.Group, error) {
	row := r.db.QueryRowContext(ctx, sqlQuery("group_get_by_id_for_user"), userID, groupID)
	group, err := scanGroup(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &group, err
}

func (r *GroupRepository) MemberRole(ctx context.Context, groupID uint64, userID uint64) (int, error) {
	var role int
	err := r.db.QueryRowContext(ctx, sqlQuery("group_member_role"), groupID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return role, err
}

func (r *GroupRepository) Update(ctx context.Context, groupID uint64, name string, avatarURL string, notice string) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("group_update"), name, nullString(avatarURL), nullString(notice), groupID)
	if err != nil {
		return err
	}
	return affectedOrNotFound(result)
}

func (r *GroupRepository) UpdateAvatar(ctx context.Context, groupID uint64, avatarURL string) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("group_update_avatar"), nullString(avatarURL), groupID)
	if err != nil {
		return err
	}
	return affectedOrNotFound(result)
}

func (r *GroupRepository) ListMembers(ctx context.Context, groupID uint64, userID uint64) ([]model.GroupMember, error) {
	if _, err := r.MemberRole(ctx, groupID, userID); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, sqlQuery("group_list_members"), groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]model.GroupMember, 0)
	for rows.Next() {
		var member model.GroupMember
		var avatarURL sql.NullString
		if err := rows.Scan(&member.UserID, &member.Username, &member.Nickname, &avatarURL, &member.Role, &member.JoinedAt); err != nil {
			return nil, err
		}
		member.AvatarURL = avatarURL.String
		members = append(members, member)
	}
	return members, rows.Err()
}

func (r *GroupRepository) AddMembers(ctx context.Context, groupID uint64, userIDs []uint64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var conversationID uint64
	if err := tx.QueryRowContext(ctx, sqlQuery("group_conversation_id"), groupID).Scan(&conversationID); err != nil {
		return err
	}
	for _, userID := range uniqueIDs(userIDs, 0) {
		if _, err := tx.ExecContext(ctx, sqlQuery("group_member_upsert"), groupID, userID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, sqlQuery("group_conversation_member_upsert"), conversationID, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *GroupRepository) RemoveMember(ctx context.Context, groupID uint64, userID uint64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var conversationID uint64
	if err := tx.QueryRowContext(ctx, sqlQuery("group_conversation_id"), groupID).Scan(&conversationID); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, sqlQuery("group_member_leave"), groupID, userID)
	if err != nil {
		return err
	}
	if err := affectedOrNotFound(result); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, sqlQuery("group_conversation_member_delete"), conversationID, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *GroupRepository) Dismiss(ctx context.Context, groupID uint64, ownerID uint64) (*model.Group, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var conversationID uint64
	var status int
	if err := tx.QueryRowContext(ctx, sqlQuery("group_dismiss_get_for_update"), groupID, ownerID).Scan(&status, &conversationID); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	if status == 1 {
		if _, err := tx.ExecContext(ctx, sqlQuery("group_dismiss"), groupID); err != nil {
			return nil, err
		}
		content := `{"text":"群聊已被群主解散"}`
		result, err := tx.ExecContext(ctx, sqlQuery("group_dismiss_system_message"), conversationID, ownerID, content)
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
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, groupID, ownerID)
}

func (r *GroupRepository) CanSendToConversation(ctx context.Context, conversationID uint64, userID uint64) (bool, error) {
	var id uint64
	err := r.db.QueryRowContext(ctx, sqlQuery("group_can_send_to_conversation"), userID, conversationID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func scanGroup(scanner interface {
	Scan(dest ...interface{}) error
}) (model.Group, error) {
	var group model.Group
	var avatarURL, notice sql.NullString
	var dismissedAt sql.NullTime
	err := scanner.Scan(
		&group.ID, &group.GroupNo, &group.Name, &avatarURL, &notice, &group.OwnerID, &group.Status,
		&dismissedAt, &group.CreatedAt, &group.UpdatedAt, &group.Conversation, &group.MemberCount,
	)
	group.AvatarURL = avatarURL.String
	group.Notice = notice.String
	if dismissedAt.Valid {
		group.DismissedAt = &dismissedAt.Time
	}
	return group, err
}

func uniqueIDs(ids []uint64, skip uint64) []uint64 {
	seen := make(map[uint64]struct{})
	result := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 || id == skip {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func affectedOrNotFound(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func IsDuplicateGroupNo(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry") && strings.Contains(err.Error(), "group_no")
}
