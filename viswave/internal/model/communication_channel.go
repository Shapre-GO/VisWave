package model

import "time"

type ChannelID int64

// От клиента В БД
type CreateChannel struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	TypeAccess  string  `json:"type_access"`
}
type CreateChannelRoom struct {
	ChannelID  int64  `json:"channel_id"`
	Title      string `json:"title"`
	TypeAccess string `json:"type_access"`
	// Эта настройка ОБЯЗАТЕЛЬНА только для обычных каналов Для орги определяется на сервисе
	TypeCommunication *string `json:"type_communication,omitempty"`
}

type GetChannelBody struct {
	ChatID      int64   `json:"chat_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	TypeAccess  string  `json:"type_access"`
	AvatarURL   *string `json:"avatar_url"` // Ставить сразу nill если было создание
	SomeUnread  bool    `json:"some_unread"`
}

type GetRoom struct {
	IsMain            bool         `json:"is_main"`
	ChannelID         int64        `json:"channel_id"`
	ChatID            int64        `json:"chat_id"`
	Title             string       `json:"title"`
	TypeAccess        string       `json:"type_access"`
	TypeCommunication string       `json:"type_communicaton"`
	CreatorID         int64        `json:"creator_id"`
	SomeUnread        bool         `json:"some_unread"`
	CreatedAt         time.Time    `json:"created_at"`
	RoomMessages      []GetMessage `json:"room_messages"`
}

type GetChannel struct {
	GetChannelBody
	Rooms []GetRoom `json:"rooms"`
}

// UPDATE ЧТобы просто не запутаться в коде смотря на входящую модель
type UpdateChannelTextFields struct {
	ChatID      int64   `json:"chat_id"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	TypeAccess  *string `json:"type_access,omitempty"`
}

// ЧТобы просто не запутаться в коде смотря на входящую модель
type UpdateChannelAvatar struct{ CreatePublicFile }

type UpdateRoomFields struct {
	ChatID     int64   `json:"chat_id"`
	Title      *string `json:"title,omitempty"`
	TypeAccess *string `json:"type_access,omitempty"`
	// Эта настройка ОБЯЗАТЕЛЬНА только для обычных каналов Для орги определяется на сервисе
	TypeCommunication *string `json:"type_communication,omitempty"`
}

// ========================================================
// USERS CONTROLE
// ========================================================

type ChannelAddMember struct {
	NewMemberID int64 `json:"new_member_id"`
	ChatID      int64 `json:"chat_id"`
}

// ========================================================
// WEBSOCKET
// ========================================================

type WebSocketDeletedChannel struct {
	ChannelID int64 `json:"channel_id"`
}
type WebSocketDeletedChannelRoom struct {
	ChannelID int64 `json:"channel_id"`
	RoomID    int64 `json:"room_id"`
}
