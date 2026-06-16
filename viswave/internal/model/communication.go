package model

import (
	"time"
)

type ChatID int64

type CreateMessage struct {
	ChatID      int64   `json:"chat_id"`
	TextContent *string `json:"text_content"`
}

// парс с бд
type Message struct {
	// Table messages
	ID          int64     `json:"id"`
	ChatID      int64     `json:"chat_id"`
	TextContent *string   `json:"text_content"`
	SenderID    int64     `json:"sender_id"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedAt   time.Time `json:"created_at"`
	// Table public_files
	Files []GetPrivateFile `json:"files"`
}
type GetMessage struct {
	Message
	// Флаг который формируется из информации chat_participants
	IsRead bool `json:"is_read"`
	// Флаг чтобы определить текущий юзер писал или нет (меньше работы фронту)
	IsAuthor bool `json:"is_author"`
}
type WebSocketMessage struct {
	RecipientID int64 `json:"recipient_id"`
	Message
}
