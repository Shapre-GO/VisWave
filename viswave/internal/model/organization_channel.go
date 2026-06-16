package model

import "time"

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОПЕРАЦИИ НАД ТАРГЕТОМ КАНАЛА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

type OrgChannelID int64

// Для создания или обновления
type CreateOrgTargetChannel struct {
	TargetType  string  `json:"target_type"` // organization , structure, section
	TargetID    int64   `json:"target_id"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description"`
}

type GetOrgTargetChannel struct {
	// Информация по каналу
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	AvatarURL   *string   `json:"avatar_url"`
	CreatedAt   time.Time `json:"created_at"`
	// Флаги фронта
	SomeUnread bool `json:"some_unread"` // есть непрочитанные
	// Права
	CanWrite    bool `json:"can_write"`
	CanModerate bool `json:"can_moderate"`
}

type GetUpdatedTargetChannel struct {
	ID          int64   `json:"id"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПОЛЬЗОВАТЕЛЬСКИЕ ОПЕРАЦИИ С КАНАЛОМ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

type InvisibleOrgChannelID int64

type JoinTooTargetChannel struct {
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
}
type SendOrgTargetMessages struct {
	RoomID      int64   `json:"room_id"`
	TextContent *string `json:"text_content"`
}

type GetOrgRoomMessage struct {
	ID            int64            `json:"id"`
	RoomID        int64            `json:"room_id"`
	TextContent   *string          `json:"text_content"`
	Files         []GetPrivateFile `json:"files"`
	UserID        int64            `json:"user_id"`
	UserLogin     string           `json:"user_login"`
	UserAvatarURL string           `json:"user_avatar_url"`
	CreatedAt     time.Time        `json:"created_at"`
}
type OrgRoom struct {
}
