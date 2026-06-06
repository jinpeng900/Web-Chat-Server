package model

import "time"

type Group struct {
	ID           uint64     `json:"id"`
	GroupNo      string     `json:"group_no"`
	Name         string     `json:"name"`
	AvatarURL    string     `json:"avatar_url"`
	Notice       string     `json:"notice"`
	OwnerID      uint64     `json:"owner_id"`
	Status       int        `json:"status"`
	MemberCount  int        `json:"member_count"`
	Conversation uint64     `json:"conversation_id,omitempty"`
	DismissedAt  *time.Time `json:"dismissed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type GroupMember struct {
	UserID    uint64    `json:"user_id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	Role      int       `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}
