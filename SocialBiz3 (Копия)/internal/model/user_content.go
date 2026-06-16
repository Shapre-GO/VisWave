package model

import "time"

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОСНОВЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Table users_blog
type UserBlog struct {
	ID       int64 `json:"id"` // PRIMARY KEY
	AuthorID int64 `json:"-"`  // ID создавшего пользователя
	// Храним только изображение если есть, тип его условно 16:5 или 5:16 определяем на фронте
	ImageUrl string `json:"image_url"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	ReactionCounter
	CreatedAt time.Time `json:"created_at"`
}

// Table users_post
type UserPost struct {
	ID        int64  `json:"id"` // PRIMARY KEY
	AuthorID  int64  `json:"-"`  // ID создавшего пользователя
	ImageUrl  string `json:"image_url"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	ShortDesc string `json:"short_desc"` // Необязательное поле
	Category  []string
	ReactionCounter
	CreatedAt time.Time `json:"created_at"`
}

// Table users_topic
type UserTopic struct {
	ID       int64  `json:"id"` // PRIMARY KEY
	AuthorID int64  `json:"-"`  // ID создавшего пользователя
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category []string
	ReactionCounter
	CreatedAt time.Time `json:"created_at"`
}

// Table users_photo_post
type UserPhotoPost struct {
	ID        int64  `json:"id"` // PRIMARY KEY
	AuthorID  int64  `json:"-"`  // ID создавшего пользователя
	ImageUrl  string `json:"image_url"`
	Title     string `json:"title"`      // Обязательно (Показ только при нажатии в полном окне)
	ShortDesc string `json:"short_desc"` // Обязательно (Показ только при нажатии в полном окне)
	Category  []string
	ReactionCounter
	CreatedAt time.Time `json:"created_at"`
}

// NON TABLE
type ReactionCounter struct {
	LikesValue   int64 `json:"likes_value"`
	CommentValue int64 `json:"comment_value"`
	ViewsValue   int64 `json:"views_value"`
	IsLiked      bool  `json:"is_liked"` // Для проверки лайкнул ли текущий пользователь данный объект
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ REQUEST METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ------
// ---- Потом сделать реализацию редактирования объектов
// --

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПЕРЕДАТЬ НА FRONTEND //==============//

// ---- Пока нет логики вывода блога в ленту. Это скорее больше как личное
// ---- Потом можно добавить чтобы оно подписоте попадалось
//type GetUserFeedBlog struct {
//	UserBlog
//	// Указатель на профиль для передачи на клиент
//	Author *UserProfile `json:"author,omitempty"` // omitempty - При nil не передаётся
//}

type GetUserFeedPost struct {
	UserPost
	// Указатель на профиль для передачи на клиент

	// ==== ЛУЧШЕ ЮЗАТЬ GetUserProfile
	Author *UserProfile `json:"author,omitempty"` // omitempty - При nil не передаётся
}

type GetUserTopic struct {
	UserTopic
	// Указатель на профиль для передачи на клиент
	Author *UserProfile `json:"author,omitempty"` // omitempty - При nil не передаётся
}

type GetUserPhotoPost struct {
	UserPhotoPost
	// Указатель на профиль для передачи на клиент
	Author *UserProfile `json:"author,omitempty"` // omitempty - При nil не передаётся
}
