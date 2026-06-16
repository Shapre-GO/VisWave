package model

import "time"

// Ссылка на вступление
type CreateInviteLink struct {
	ExpiresAt  time.Time `json:"expires_at"`
	UsageLimit *int64    `json:"usage_limit"`
	LinkHash   string    `json:"-"`
}

type GetOrgMember struct {
	// org_N_members
	ID   int64  `json:"member_id"`
	Role string `json:"role"`
	// Flags
	ChatStatus      *string `json:"chat_status"`
	ChatCanWrite    *bool   `json:"chat_can_write"`
	ChatCanModerate *bool   `json:"chat_can_moderate"`
	// users
	Login string `json:"login"`
	// avatar
	AvatarURL *string `json:"avatar_url"`
}

type EditTargetMemberAccessRights struct {
	MemberID        int64   `json:"member_id"`
	Role            *string `json:"role"`
	ChatCanWrite    *bool   `json:"chat_can_write"`
	ChatCanModerate *bool   `json:"chat_can_moderate"`
}

type DeleteTargetMember struct {
	MemberID int64 `json:"member_id"`
}

type GetOrgChatPanel struct {
	Channels []GetTargetChannel `json:"channels"`
}
type GetTargetChannel struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Description   *string   `json:"description"`
	AvatarURL     *string   `json:"avatar_url"`
	SomeUnread    bool      `json:"some_unread"`
	LastMessageID *int64    `json:"last_message_id"`
	CreatedAt     time.Time `json:"created_at"`
	// Права
	ChatCanWrite    bool `json:"chat_can_write"`
	ChatCanModerate bool `json:"chat_can_moderate"`
}
type GetTargetRooms struct {
	Rooms []GetTargetRoom `json:"rooms"`
}
type GetTargetRoom struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	IsMain        string `json:"is_main"`
	TypeAccess    string `json:"type_access"`
	SomeUnread    bool   `json:"some_unread"`
	LastMessageID *int64 `json:"last_message_id"`
}

type GetRoomMessage struct {
	ID          int64      `json:"id"`
	RoomID      int64      `json:"room_id"`
	TextContent *string    `json:"text_content"`
	SenderID    int64      `json:"sender_id"`
	UpdatedAt   *time.Time `json:"updated_at"`
	CreatedAt   time.Time  `json:"created_at"`
	FilesURL    []string   `json:"files_url"`
}
type SendRoomMessage struct {
	RoomID      int64    `json:"room_id"`
	TextContent string   `json:"text_content"`
	FilesKey    []string `json:"-"`
}
type WebSocketDeletedRoomMessage struct {
	RoomID    int64 `json:"room_id"`
	MessageID int64 `json:"message_id"`
}
