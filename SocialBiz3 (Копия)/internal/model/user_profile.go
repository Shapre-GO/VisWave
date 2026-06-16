package model

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОСНОВЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Table users_profile
type UserProfile struct {
	UserID    int64  `json:"user_id"` // PRIMARY KEY, REFERENCES users(id)
	UserLogin string `json:"user_login"`
	UserName  string `json:"username"`
	AvatarUrl string `json:"avatar_url"`
	Bio       string `json:"bio"`

	CountFollower  int64 `json:"count_follower"`
	CountFollowing int64 `json:"count_following"`
	CountBlogs     int64 `json:"count_blogs"`
	CountPosts     int64 `json:"count_posts"`
	CountTopics    int64 `json:"count_topics"`
	CountPhotoPost int64 `json:"count_photo_posts"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПЕРЕДАТЬ НА FRONTEND //==============//
type GetUserProfile struct {
	UserProfile
	IsFollow bool
}

// ДЛЯ ПЕРЕДАЧИ КОНТЕНТА ИСПОЛЬЗУЮ СТАНДАРТНЫЕ МОДЕЛИ ИЗ USER_CONTENT.GO

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ REQUEST METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПОЛУЧИТЬ С FRONTEND //==============//

// Возможные поля:
//
//	1 - username (len()<100)
//	2 - bio (len()<300)
type ReqUpdateUserProfileField struct {
	Field string `json:"field"`
	Value string `json:"value"`
}

// Просто форма чтобы запихать туда данные для удобства
type ReqGetProfileContent struct {
	UserID    int64 `json:"-"`
	AuthorID  int64 `json:"-"`
	LimitGet  int64 `json:"-"`
	LastGetID int64 `json:"-"`
}
