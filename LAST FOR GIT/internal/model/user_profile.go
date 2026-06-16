package model

import "time"

type GetUserProfile struct {
	// Table users
	ID        int64     `json:"id"`
	Login     string    `json:"login"`
	CreatedAt time.Time `json:"created_at"`
	// Table users_profile
	Username  *string `json:"username"`
	AvatarURL *string `json:"avatar_url"`
	BIO       *string `json:"bio"`
	// -- счётчики подписок
	CountFollower  int64 `json:"count_follower"`
	CountFollowing int64 `json:"count_following"`
	// -- счётчики контента
	CountBlog  int64 `json:"count_blog"`
	CountPost  int64 `json:"count_post"`
	CountTopic int64 `json:"count_topic"`
	CountPin   int64 `json:"count_pin"`
	// Независимая (Это профиль того кто просит или нет)
	IsOwner bool `json:"is_owner"`
}

// === UPDATE
type EditProfileFields struct {
	// Аватарка передаётся только с сервиса после S3
	AvatarURL *string `json:"avatar_url,omitempty"`
	UserName  *string `json:"username"`
	BIO       *string `json:"bio"`
}
