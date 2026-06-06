package model

import "time"

type User struct {
	ID           uint64
	Username     string
	PasswordHash string
	Nickname     string
	AvatarURL    string
	Bio          string
	Status       int
	LastOnlineAt *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
