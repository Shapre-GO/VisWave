package model

import "time"

type CommentID int64
type AuthorLiked bool

type CreateUserContentComment struct {
	ContentID   int64  `json:"content_id"`
	ParentID    *int64 `json:"parent_id,omitempty"`
	TextContent string `json:"text_content"`
}

type GetUserContentComment struct {
	// Table @users_content_comments
	ID            int64     `json:"id"`
	ContentID     int64     `json:"content_id"`
	CommentatorID int64     `json:"commentator_id"`
	ParentID      *int64    `json:"parent_id"`
	AuthorLiked   bool      `json:"author_liked"`
	CountLikes    int64     `json:"count_likes"`
	CountResponse int64     `json:"count_response"`
	TextContent   *string   `json:"text_content"`
	IsDeleted     bool      `json:"is_deleted"`
	CreatedAt     time.Time `json:"created_at"`
	// Table @users
	CommentatorLogin string `json:"commentator_login"`
	// Table @users_profile
	CommentatorAvatarURL *string `json:"commentator_avatar_url"`
	// Logical Flag
	IsAuthor bool `json:"is_author"`
	IsLiked  bool `json:"is_liked"`
}
