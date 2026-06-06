package model

import "time"

type Conversation struct {
	ID            uint64     `json:"id"`
	Type          int        `json:"type"`
	Peer          FriendUser `json:"peer"`
	Group         *Group     `json:"group,omitempty"`
	LastMessage   string     `json:"last_message"`
	LastMessageAt *time.Time `json:"last_message_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type Message struct {
	ID             uint64     `json:"id"`
	ConversationID uint64     `json:"conversation_id"`
	SenderID       uint64     `json:"sender_id"`
	Sender         FriendUser `json:"sender,omitempty"`
	MessageType    int        `json:"message_type"`
	Content        any        `json:"content"`
	Status         int        `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
}

type FileMeta struct {
	ID           uint64     `json:"file_id"`
	FileType     string     `json:"file_type"`
	OriginalName string     `json:"original_name"`
	URL          string     `json:"url"`
	ThumbURL     string     `json:"thumb_url,omitempty"`
	MimeType     string     `json:"mime_type"`
	FileExt      string     `json:"file_ext,omitempty"`
	Size         uint64     `json:"size"`
	Width        uint       `json:"width,omitempty"`
	Height       uint       `json:"height,omitempty"`
	Duration     uint       `json:"duration,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}
