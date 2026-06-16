package model

type AccessRights []byte

type GetMember struct {
	ChatID        int64   `json:"chat_id"`
	UserID        int64   `json:"user_id"`
	UserRole      string  `json:"user_role"`
	UserLogin     int64   `json:"user_login"`
	UserAvatarURL *string `json:"user_avatar_url"`
}
