package model

type GetChatP2P struct {
	// Recipien - это получатель
	ChatID            *int64       `json:"chat_id"`
	RecipienAvatarURL *string      `json:"recipient_avatar_url"`
	RecipienLogin     string       `json:"recipient_login"`
	RecipientID       int64        `json:"recipient_id"`
	Messages          []GetMessage `json:"messages"`
}
type CreateChatP2P struct {
	// Айди с кем создаётся чат
	RecipientID int64
	// Текст для первого сообщения
	TextContent string
}

type WebSocketDeleteChatP2P struct {
	ChatID    int64 `json:"chat_id"`
	AMemberID int64 `json:"a_member_id"`
	BMemberID int64 `json:"b_member_id"`
}
