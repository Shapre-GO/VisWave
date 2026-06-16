package model

type CreateChatGroup struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	TypeAccess  string  `json:"type_access"`
}
type GetChatGroup struct {
	ChatID      int64   `json:"chat_id"`
	Title       string  `json:"title"`
	AvatarURL   *string `json:"avatar_url"`
	Description *string `json:"description"`
	TypeAccess  string  `json:"type_access"`
}
type UpdateChatGroupTextFields struct {
	ChatID      int64   `json:"chat_id"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	TypeAccess  *string `json:"type_access,omitempty"`
}
type UpdateChatGroupAvatar struct{ CreatePublicFile }

type ChatGroupAddMember struct {
	ChatID   int64 `json:"chat_id"`
	MemberID int64 `json:"member_id"`
}

type WebSocketUpdateChatGroupAvatar struct {
	ChatID    int64  `json:"chat_id"`
	AvatarURL string `json:"avatar_url"`
}
type WebSocketDeletedChatGroup struct {
	ChatID int64 `json:"chat_id"`
}
