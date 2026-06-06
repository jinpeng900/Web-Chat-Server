package model

import "time"

type FriendUser struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	Bio       string    `json:"bio,omitempty"`
	Remark    string    `json:"remark,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type FriendRequest struct {
	ID         uint64     `json:"id"`
	FromUserID uint64     `json:"from_user_id"`
	ToUserID   uint64     `json:"to_user_id"`
	Message    string     `json:"message"`
	Status     int        `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	FromUser   FriendUser `json:"from_user"`
	ToUser     FriendUser `json:"to_user"`
}
