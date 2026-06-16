package model

type CreateChatP2P struct {
	UserID      int64  `json:"user_id"`
	TextContent string `json:"text_content"`
}

type GetChatP2P struct {
	ChatID    int64         `json:"chat_id"`
	UserLogin string        `json:"user_login"`
	UserID    int64         `json:"user_id"`
	AvatarURL string        `json:"avatar_url"`
	Messages  []*GetMessage `json:"messages"`
}
