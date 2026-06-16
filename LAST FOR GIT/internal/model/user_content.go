package model

import "time"

type CreateUserContent struct {
	TargetType  string   `json:"target_type"`
	Title       string   `json:"title"`
	Description *string  `json:"description,omitempty"`
	TextContent *string  `json:"text_content,omitempty"`
	HashTags    []string `json:"hashtags,omitempty"`
	FilesURL    []string `json:"-"`
}
type UpdateUserContent struct {
	ContentID   int64   `json:"content_id"`
	TargetType  string  `json:"target_type"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	TextContent *string `json:"text_content,omitempty"`
}
type GetUserContent struct {
	// --- table users_profile
	AuthorAvatarURL *string
	// --- table users
	AuthorLogin string
	// --- table user_content
	ID            int64
	TargetType    string
	AuthorID      int64
	Title         string
	Description   *string
	TextContent   *string
	CountLikes    int64
	CountComments int64
	CreatedAt     time.Time
	// --- Независимая currentUID = authorID
	IsAuthor bool
	IsLiked  bool
	// --- table public_files
	FilesURLS []string
	// --- table user_content_hashtags
	HashTags []string
}
