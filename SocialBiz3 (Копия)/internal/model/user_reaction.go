package model

import "time"

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОСНОВЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Table likes. + Скрипт для ReactionCounter
type Like struct {
	ID         int64     `json:"id"`          // PRIMARY KEY
	FanID      int64     `json:"fan_id"`      // Тот кто лайкнул
	AuthorID   int64     `json:"author_id"`   // КОМУ ЛАЙКНУЛИ. Отслеживаем только ради того чтобы сделать статистику в профе
	ObjectID   int64     `json:"object_id"`   // На какой объект лайк
	ObjectType string    `json:"object_type"` // Тип объекта blog/post/topic/photo_post
	CreatedAt  time.Time `json:"created_at"`
	// UNIQUE(fan_id, object_type, object_id)  -- один лайк на сущность
}

// Table comments. + Скрипт для ReactionCounter
type Comment struct {
	ID         int64     `json:"id"`          // PRIMARY KEY
	FanID      int64     `json:"fan_id"`      // Тот кто лайкнул
	AuthorID   int64     `json:"author_id"`   // КОМУ ЛАЙКНУЛИ. Отслеживаем только ради того чтобы сделать статистику в профе
	ObjectID   int64     `json:"object_id"`   // На какой объект лайк
	ObjectType string    `json:"object_type"` // Тип объекта blog/post/topic/photo_post
	Content    string    `json:"content"`     // Сам комментарий. Ограничить до 100 символов.
	CreatedAt  time.Time `json:"created_at"`
}

// Table following
type Following struct {
	FollowerID  int64     `json:"follower_id"`  // кто подписался
	FollowingID int64     `json:"following_id"` // на кого подписался
	CreatedAt   time.Time `json:"created_at"`
	// PRIMARY KEY (follower_id, following_id)
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ REQUEST METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

type ReqDeleteLike struct {
	FanID      int64  `json:"-"`
	ObjectID   int64  `json:"object_id"`   // На какой объект был лайк
	ObjectType string `json:"object_type"` // Тип объекта blog/post/topic/photo_post
}

type ReqDeleteComment struct {
	FanID     int64 `json:"-"`
	CommentID int64 `json:"comment_id"` // Какой именно коментарий нужно удалить

	// НИЖЕ ПОКА ОСТАВЛЕНО ДЛЯ СОВМЕСТИМОСТИ, УДАЛИТЬ ПРИ ПЕРВОЙ ЖЕ ВОЗМОЖНОСТИ
	// ТАКЖЕ ИЗМЕНИТЬ (h *UserReactionRepo) DeleteComment
	ObjectID   int64  `json:"object_id"`   // На какой объект был лайк
	ObjectType string `json:"object_type"` // Тип объекта blog/post/topic/photo_post
}

type ReqDeleteFollowing struct {
	FollowerID  int64 `json:"-"`            // Айди текущего пользователя
	FollowingID int64 `json:"following_id"` // От кого отписаться
}
