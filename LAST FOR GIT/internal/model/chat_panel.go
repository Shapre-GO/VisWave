package model

import "time"

type GetPanelChat struct {
	ID                 int64      `json:"id"`
	Title              string     `json:"title"`
	AvatarURL          *string    `json:"avatar_url"`
	SomeUnread         bool       `json:"some_unread"`
	LastMessagePreview *string    `json:"last_message_preview"`
	LastMessageTimeSet *time.Time `json:"last_message_time_set"`
}
