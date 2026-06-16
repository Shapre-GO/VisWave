package model

import "time"

type GetMessage struct {
	ID          int64      `json:"id"`
	ChatID      int64      `json:"chat_id"`
	TextContent *string    `json:"text_content"`
	SenderID    int64      `json:"sender_id"`
	UpdatedAt   *time.Time `json:"updated_at"`
	CreatedAt   time.Time  `json:"created_at"`
	FilesURL    []string   `json:"files_url"`
}
type SendMessage struct {
	ChatID      int64    `json:"chat_id"`
	TextContent string   `json:"text_content"`
	FilesKey    []string `json:"-"`
}
type WebSocketDeletedMessage struct {
	ChatID    int64 `json:"chat_id"`
	MessageID int64 `json:"message_id"`
}
