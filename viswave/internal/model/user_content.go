package model

import "time"

type ContentID int
type ContentFilesID []int64

type GetUserProfile struct {
	UserID    int64   `json:"user_id"`
	UserName  *string `json:"username"`
	AvatarUrl *string `json:"avatar_url"`
	BIO       *string `json:"bio"`

	CountFollower  int64 `json:"count_follower"`
	CountFollowing int64 `json:"count_following"`

	CountBlog  int64 `json:"count_blog"`
	CountPost  int64 `json:"count_post"`
	CountTopic int64 `json:"count_topic"`
	CountPin   int64 `json:"count_pin"`

	CreatedAt time.Time `json:"created_at"`
}

type CreateUserContent struct {
	TargetType  string   `json:"target_type"`
	Title       string   `json:"title"`
	Description *string  `json:"description,omitempty"`
	TextContent *string  `json:"text_content,omitempty"`
	HashTags    []string `json:"hashtags,omitempty"`
}

// Cтруктура для парса именно с базы данных
type ParsingUserContent struct {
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
	// --- table users_profile
	AuthorAvatarURL *string
	// --- table users
	AuthorLogin string
	// --- table public_files
	FilesURLS []string
	// --- table user_content_hashtags
	HashTags []string
}

type ReqUpdateUserContent struct {
	ID          int64   `json:"id"`
	TargetType  string  `json:"target_id"` // Такжп проверку в sql сделать что действительно то передали. Если нет, то ошибка
	Title       *string `json:"title"`
	Description *string `json:"description"`
	TextContent *string `json:"text_content"`

	DeleteFilesID []int64            `json:"delete_files_id"`
	NewFiles      []CreatePublicFile `json:"-"`

	DeleteTagsID []string `json:"delete_tags_id"`
	NewTags      []string `json:"new_tags"`
}

type GetUserContent struct {
}
type UpdatedUserContent struct {
}
