package model

import "time"

type CreateChatChannel struct {
	Title      string  `json:"title"`
	AvatarURL  *string `json:"-"`
	TypeAccess string  `json:"type_access"`
}

type GetChatChannel struct {
	ID          int64                `json:"id"`
	Title       string               `json:"title"`
	AvatarURL   *string              `json:"avatar_url"`
	Description *string              `json:"description"`
	TypeAccess  string               `json:"type_access"`
	CreatedAt   time.Time            `json:"created_at"`
	Rooms       []GetChatChannelRoom `json:"rooms"`
}
type GetChatChannelRoom struct {
	ChannelID         int64     `json:"channel_id"`
	ID                int64     `json:"id"`
	IsMain            bool      `json:"IsMain"`
	Title             string    `json:"title"`
	TypeAccess        string    `json:"type_access"`
	TypeCommunication string    `json:"type_communication"`
	CreatedAt         time.Time `json:"created_at"`
	// Adaptive Flag -- Добавил для того чтобы запрашивали переписку именно с этого места
	LastReadID int64 `json:"last_read_id"`
	// Visual Flag
	SomeUnread bool `json:"some_unread"`
	// Access Rights
	CanWrite    bool `json:"can_write"`
	CanModerate bool `json:"can_moderate"`
}

type ParsingChatRights struct {
	ChatID      int64
	CanWrite    bool
	CanModerate bool
}
