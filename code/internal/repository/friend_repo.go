package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"network-chat-go/internal/model"
)

type FriendRepository struct {
	db *sql.DB
}

func NewFriendRepository(db *sql.DB) *FriendRepository {
	return &FriendRepository{db: db}
}

func (r *FriendRepository) SearchUsers(ctx context.Context, currentUserID uint64, keyword string, limit int) ([]model.FriendUser, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []model.FriendUser{}, nil
	}
	rows, err := r.db.QueryContext(ctx, sqlQuery("friend_search_users"), currentUserID, "%"+keyword+"%", "%"+keyword+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.FriendUser, 0)
	for rows.Next() {
		user, err := scanFriendUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *FriendRepository) ListFriends(ctx context.Context, userID uint64) ([]model.FriendUser, error) {
	rows, err := r.db.QueryContext(ctx, sqlQuery("friend_list"), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	friends := make([]model.FriendUser, 0)
	for rows.Next() {
		var friend model.FriendUser
		var avatarURL, bio, remark sql.NullString
		if err := rows.Scan(&friend.ID, &friend.Username, &friend.Nickname, &avatarURL, &bio, &remark, &friend.CreatedAt); err != nil {
			return nil, err
		}
		friend.AvatarURL = avatarURL.String
		friend.Bio = bio.String
		friend.Remark = remark.String
		friends = append(friends, friend)
	}
	return friends, rows.Err()
}

func (r *FriendRepository) GetFriend(ctx context.Context, userID uint64, friendID uint64) (*model.FriendUser, error) {
	var friend model.FriendUser
	var avatarURL, bio, remark sql.NullString
	err := r.db.QueryRowContext(ctx, sqlQuery("friend_get"), userID, friendID).Scan(&friend.ID, &friend.Username, &friend.Nickname, &avatarURL, &bio, &remark, &friend.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	friend.AvatarURL = avatarURL.String
	friend.Bio = bio.String
	friend.Remark = remark.String
	return &friend, nil
}

func (r *FriendRepository) IsFriend(ctx context.Context, userID uint64, friendID uint64) (bool, error) {
	var id uint64
	err := r.db.QueryRowContext(ctx, sqlQuery("friend_is_friend"), userID, friendID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *FriendRepository) CreateRequest(ctx context.Context, fromUserID uint64, toUserID uint64, message string) (uint64, error) {
	result, err := r.db.ExecContext(ctx, sqlQuery("friend_request_create"), fromUserID, toUserID, nullString(message))
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return uint64(id), err
}

func (r *FriendRepository) ListRequests(ctx context.Context, userID uint64, direction string) ([]model.FriendRequest, error) {
	query := sqlQuery("friend_requests_received")
	if direction == "sent" {
		query = sqlQuery("friend_requests_sent")
	}
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	requests := make([]model.FriendRequest, 0)
	for rows.Next() {
		req, err := scanFriendRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}
	return requests, rows.Err()
}

func (r *FriendRepository) GetRequestForUpdate(ctx context.Context, tx *sql.Tx, requestID uint64) (*model.FriendRequest, error) {
	req := model.FriendRequest{}
	var message sql.NullString
	err := tx.QueryRowContext(ctx, sqlQuery("friend_request_get_for_update"), requestID).Scan(&req.ID, &req.FromUserID, &req.ToUserID, &message, &req.Status, &req.CreatedAt, &req.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	req.Message = message.String
	return &req, nil
}

func (r *FriendRepository) AcceptRequest(ctx context.Context, requestID uint64, handlerUserID uint64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	req, err := r.GetRequestForUpdate(ctx, tx, requestID)
	if err != nil {
		return err
	}
	if req.ToUserID != handlerUserID {
		return ErrNotFound
	}
	if req.Status != 0 {
		return ErrConflict
	}

	if _, err := tx.ExecContext(ctx, sqlQuery("friend_request_accept"), requestID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, sqlQuery("friendships_upsert_pair"), req.FromUserID, req.ToUserID, req.ToUserID, req.FromUserID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *FriendRepository) RejectRequest(ctx context.Context, requestID uint64, handlerUserID uint64) error {
	result, err := r.db.ExecContext(ctx, sqlQuery("friend_request_reject"), requestID, handlerUserID)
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

func scanFriendUser(scanner interface {
	Scan(dest ...interface{}) error
}) (model.FriendUser, error) {
	var user model.FriendUser
	var avatarURL, bio sql.NullString
	err := scanner.Scan(&user.ID, &user.Username, &user.Nickname, &avatarURL, &bio, &user.CreatedAt)
	user.AvatarURL = avatarURL.String
	user.Bio = bio.String
	return user, err
}

func scanFriendRequest(rows *sql.Rows) (model.FriendRequest, error) {
	var req model.FriendRequest
	var message sql.NullString
	var fromAvatar, fromBio, toAvatar, toBio sql.NullString
	err := rows.Scan(
		&req.ID, &req.FromUserID, &req.ToUserID, &message, &req.Status, &req.CreatedAt, &req.UpdatedAt,
		&req.FromUser.ID, &req.FromUser.Username, &req.FromUser.Nickname, &fromAvatar, &fromBio, &req.FromUser.CreatedAt,
		&req.ToUser.ID, &req.ToUser.Username, &req.ToUser.Nickname, &toAvatar, &toBio, &req.ToUser.CreatedAt,
	)
	req.Message = message.String
	req.FromUser.AvatarURL = fromAvatar.String
	req.FromUser.Bio = fromBio.String
	req.ToUser.AvatarURL = toAvatar.String
	req.ToUser.Bio = toBio.String
	return req, err
}
