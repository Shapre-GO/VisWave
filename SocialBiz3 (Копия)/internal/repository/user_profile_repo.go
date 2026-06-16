package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/jackc/pgx/v5"
)

type UserProfileRepo struct{}

func NewUserProfileRepo() *UserProfileRepo {
	return &UserProfileRepo{}
}

// Используем для получения основы "type UserProfile struct". Потом статы берем отдельно считая их в сервисе
func (r *UserProfileRepo) GetUserProfile(ctx context.Context, userId int64) (model.GetUserProfile, error) {
	query := `--sql
		-- Выбираем что хотим отдать обратно потом
		SELECT 
			up.user_id, u.login, up.username, 
			up.avatar_url, up.bio,
			up.count_follower, up.count_following,
			up.count_blogs, up.count_posts, up.count_topics, up.count_photo_posts,
			-- Делаем кейс для булевой, для проверки подписки
			CASE 
				WHEN f.follower_id IS NOT NULL THEN true 
				ELSE false 
			END AS is_follow
		-- Указываю откуда основа 
		FROM users_profile up
		-- Куда заходим дальше + LEFT чтобы вернуть даже если нет ничего
		LEFT JOIN following f 
			-- Делаем соединения. Тот на кого подписан (КТО-ТО) = айди пользователя профиля
			ON f.following_id = up.user_id
			-- Делаем важное уточнение. ЧТО ПОДПИСЧИК = АЙДИ пользователя который ищет
			AND f.follower_id = $1
		LEFT JOIN users u
			ON up.user_id = u.id
		-- Делаем фильтрацию основной таблицы для получения 1-го результата
		WHERE up.user_id = $1
	`

	var profile model.GetUserProfile

	err := db.Pool.QueryRow(ctx, query, userId).Scan(
		&profile.UserID, &profile.UserLogin, &profile.UserName,
		&profile.AvatarUrl, &profile.Bio,
		&profile.CountFollower, &profile.CountFollowing,
		&profile.CountBlogs, &profile.CountPosts, &profile.CountTopics, &profile.CountPhotoPost,
		&profile.IsFollow,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.GetUserProfile{}, domain.ErrRepoNotFound
		}
		log.Println(err)
		return model.GetUserProfile{}, domain.ErrRepoInternal
	}

	return profile, nil
}

// Позволяет менять обновлять поля профиля. По факту универсал после того как кол-во строк в таблице увеличиться мы всё ещё можем использовать её
func (r *UserProfileRepo) UpdateProfileFields(ctx context.Context, userID int64, params *model.ReqUpdateUserProfileField) error {
	query := fmt.Sprintf(`UPDATE users_profile SET %s = $1 WHERE user_id = $2`, params.Field)
	_, err := db.Pool.Exec(ctx, query, params.Value, userID)

	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

// Только под обновление аватара. Отдельно ибо логика может измениться.
// Например по хорошему сделать полноценный запрос чтобы найти прошлое изображение (Аватар) и удалить его из облака (Экономия места)
func (r *UserProfileRepo) UpdateProfileAvatar(ctx context.Context, userID int64, avatarURL string) error {
	query := `UPDATE users_profile SET avatar_url = $1 WHERE user_id = $2`
	_, err := db.Pool.Exec(ctx, query, avatarURL, userID)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// (r *UserProfileRepo) GetProfileBlogs - для получения блогов с профиля
//
//	ПРИНИМАЕТ:
//	1 - CTX                         type ReqGetProfileContent struct {
//	2 - UserID     | int64 | <-- |  	UserID    int64 `json:"-"`
//	3 - AuthorID   | int64 | <-- |  	AuthorID  int64 `json:"-"`
//	4 - LimitGet   | int64 | <-- |  	LimitGet  int64 `json:"-"`
//	5 - LastGetID  | int64 | <-- |  	LastGetID int64 `json:"-"`
//								    }
//	ПЕРЕДАЁТ:
//		type UserBlog struct {
//			ID       int64 `json:"id"` // PRIMARY KEY
//			AuthorID int64 `json:"-"`  // ID создавшего пользователя
//
//			ImageUrl string `json:"image_url"`
//			Title    string `json:"title"`
//			Content  string `json:"content"`
//			ReactionCounter{
//				LikesValue   int64 `json:"likes_value"`
//				CommentValue int64 `json:"comment_value"`
//				ViewsValue   int64 `json:"views_value"`
//				IsLiked      bool  `json:"is_liked"`
//			}
//			CreatedAt time.Time `json:"created_at"`
//		}
func (r *UserProfileRepo) GetProfileBlogs(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserBlog, error) {

	query := `--sql
		SELECT ub.id, ub.image_url, ub.title, ub.content,
			ub.likes_value, ub.comment_value, ub.views_value, ub.created_at,
			-- КОГДА l.fan_id НЕ NULL ТОГДА true ИНАЧЕ false НАЗОВИ ЕГО is_liked (И ВЕРНИ)
			CASE WHEN l.fan_id IS NOT NULL THEN true ELSE false END AS is_liked
		FROM users_blog ub
		LEFT JOIN likes l ON l.object_id = ub.id
			AND l.object_type = 'blog'
			AND l.fan_id = $1
		WHERE ub.author_id = $2
		ORDER BY created_at DESC LIMIT $3 OFFSET $4

	`

	rows, err := db.Pool.Query(ctx, query, params.UserID, params.AuthorID, params.LimitGet, params.LastGetID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []model.UserBlog{}, domain.ErrRepoNotFound
		}
		return []model.UserBlog{}, domain.ErrRepoInternal
	}

	var blogs []model.UserBlog
	for rows.Next() {
		var blog model.UserBlog

		err := rows.Scan(
			&blog.ID, &blog.ImageUrl, &blog.Title, &blog.Content, &blog.LikesValue, &blog.CommentValue, &blog.ViewsValue, &blog.CreatedAt, &blog.IsLiked,
		)
		if err != nil {
			return []model.UserBlog{}, domain.ErrRepoFailedScan
		}
		blogs = append(blogs, blog)
	}
	return blogs, nil
}

// (r *UserProfileRepo) GetProfilePosts - для получения постов с профиля
//
//	ПРИНИМАЕТ:
//	1 - CTX                         type ReqGetProfileContent struct {
//	2 - UserID     | int64 | <-- |  	UserID    int64 `json:"-"`
//	3 - AuthorID   | int64 | <-- |  	AuthorID  int64 `json:"-"`
//	4 - LimitGet   | int64 | <-- |  	LimitGet  int64 `json:"-"`
//	5 - LastGetID  | int64 | <-- |  	LastGetID int64 `json:"-"`
//								    }
//	ПЕРЕДАЁТ:
//		type UserPost struct {
//			ID        int64  `json:"id"` // PRIMARY KEY
//			AuthorID  int64  `json:"-"`  // ID создавшего пользователя
//			ImageUrl  string `json:"image_url"`
//			Title     string `json:"title"`
//			Content   string `json:"content"`
//			ShortDesc string `json:"short_desc"` // Необязательное поле
//			Category  []string
//			ReactionCounter{
//				LikesValue   int64 `json:"likes_value"`
//				CommentValue int64 `json:"comment_value"`
//				ViewsValue   int64 `json:"views_value"`
//				IsLiked      bool  `json:"is_liked"`
//			}
//			CreatedAt time.Time `json:"created_at"`
//		}
func (r *UserProfileRepo) GetProfilePosts(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserPost, error) {
	query := `
		SELECT up.id, up.image_url, up.title, up.content, up.short_desc, up.category,
			up.likes_value, up.comment_value, up.views_value, up.created_at,
			-- КОГДА l.fan_id НЕ NULL ТОГДА true ИНАЧЕ false НАЗОВИ ЕГО is_liked (И ВЕРНИ)
			CASE WHEN l.fan_id IS NOT NULL THEN true ELSE false END AS is_liked
		FROM users_post up
		LEFT JOIN likes l ON l.object_id = up.id
			AND l.object_type = 'post'
			AND l.fan_id = $1
		WHERE up.author_id = $2
		ORDER BY created_at DESC LIMIT $3 OFFSET $4

	`

	rows, err := db.Pool.Query(ctx, query, params.UserID, params.AuthorID, params.LimitGet, params.LastGetID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []model.UserPost{}, domain.ErrRepoNotFound
		}
		return []model.UserPost{}, domain.ErrRepoInternal
	}

	var posts []model.UserPost
	for rows.Next() {
		var post model.UserPost

		err := rows.Scan(
			&post.ID, &post.ImageUrl, &post.Title, &post.Content, &post.ShortDesc, &post.Category,
			&post.LikesValue, &post.CommentValue, &post.ViewsValue, &post.CreatedAt, &post.IsLiked,
		)
		if err != nil {
			return []model.UserPost{}, domain.ErrRepoFailedScan
		}
		posts = append(posts, post)
	}
	return posts, nil
}

// (r *UserProfileRepo) GetProfileTopics - для получения топиков с профиля
//
//	ПРИНИМАЕТ:
//	1 - CTX                         type ReqGetProfileContent struct {
//	2 - UserID     | int64 | <-- |  	UserID    int64 `json:"-"`
//	3 - AuthorID   | int64 | <-- |  	AuthorID  int64 `json:"-"`
//	4 - LimitGet   | int64 | <-- |  	LimitGet  int64 `json:"-"`
//	5 - LastGetID  | int64 | <-- |  	LastGetID int64 `json:"-"`
//								    }
//	ПЕРЕДАЁТ:
//		type UserTopic struct {
//			ID       int64  `json:"id"` // PRIMARY KEY
//			AuthorID int64  `json:"-"`  // ID создавшего пользователя
//			Title    string `json:"title"`
//			Content  string `json:"content"`
//			Category []string
//			ReactionCounter{
//				LikesValue   int64 `json:"likes_value"`
//				CommentValue int64 `json:"comment_value"`
//				ViewsValue   int64 `json:"views_value"`
//				IsLiked      bool  `json:"is_liked"`
//			}
//			CreatedAt time.Time `json:"created_at"`
//		}
func (r *UserProfileRepo) GetProfileTopics(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserTopic, error) {
	query := `
		SELECT ut.id, ut.title, ut.content, ut.category,
			ut.likes_value, ut.comment_value, ut.views_value, ut.created_at,
			-- КОГДА l.fan_id НЕ NULL ТОГДА true ИНАЧЕ false НАЗОВИ ЕГО is_liked (И ВЕРНИ)
			CASE WHEN l.fan_id IS NOT NULL THEN true ELSE false END AS is_liked
		FROM users_topic ut
		LEFT JOIN likes l ON l.object_id = ut.id
			AND l.object_type = 'post'
			AND l.fan_id = $1
		WHERE ut.author_id = $2
		ORDER BY created_at DESC LIMIT $3 OFFSET $4

	`

	rows, err := db.Pool.Query(ctx, query, params.UserID, params.AuthorID, params.LimitGet, params.LastGetID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []model.UserTopic{}, domain.ErrRepoNotFound
		}
		return []model.UserTopic{}, domain.ErrRepoInternal
	}

	var topics []model.UserTopic
	for rows.Next() {
		var topic model.UserTopic

		err := rows.Scan(
			&topic.ID, &topic.Title, &topic.Content, &topic.Category,
			&topic.LikesValue, &topic.CommentValue, &topic.ViewsValue, &topic.CreatedAt, &topic.IsLiked,
		)
		if err != nil {
			log.Print(err)
			return []model.UserTopic{}, domain.ErrRepoFailedScan
		}
		topics = append(topics, topic)
	}
	return topics, nil
}

// (r *UserProfileRepo) GetProfilePhotoPosts - для получения фото постов с профиля
//
//	ПРИНИМАЕТ:
//	1 - CTX                         type ReqGetProfileContent struct {
//	2 - UserID     | int64 | <-- |  	UserID    int64 `json:"-"`
//	3 - AuthorID   | int64 | <-- |  	AuthorID  int64 `json:"-"`
//	4 - LimitGet   | int64 | <-- |  	LimitGet  int64 `json:"-"`
//	5 - LastGetID  | int64 | <-- |  	LastGetID int64 `json:"-"`
//								    }
//	ПЕРЕДАЁТ:
//		type UserPhotoPost struct {
//			ID        int64  `json:"id"` // PRIMARY KEY
//			AuthorID  int64  `json:"-"`  // ID создавшего пользователя
//			ImageUrl  string `json:"image_url"`
//			Title     string `json:"title"`      // Обязательно (Показ только при нажатии в полном окне)
//			ShortDesc string `json:"short_desc"` // Обязательно (Показ только при нажатии в полном окне)
//			Category  []string
//			ReactionCounter{
//				LikesValue   int64 `json:"likes_value"`
//				CommentValue int64 `json:"comment_value"`
//				ViewsValue   int64 `json:"views_value"`
//				IsLiked      bool  `json:"is_liked"`
//			}
//			CreatedAt time.Time `json:"created_at"`
//		}
func (r *UserProfileRepo) GetProfilePhotoPosts(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserPhotoPost, error) {

	query := `
		SELECT pp.id, pp.image_url, pp.title, pp.short_desc, pp.category,
			pp.likes_value, pp.comment_value, pp.views_value, pp.created_at,
			-- КОГДА l.fan_id НЕ NULL ТОГДА true ИНАЧЕ false НАЗОВИ ЕГО is_liked (И ВЕРНИ)
			CASE WHEN l.fan_id IS NOT NULL THEN true ELSE false END AS is_liked
		FROM users_photo_post pp
		LEFT JOIN likes l ON l.object_id = pp.id
			AND l.object_type = 'post'
			AND l.fan_id = $1
		WHERE pp.author_id = $2
		ORDER BY created_at DESC LIMIT $3 OFFSET $4

	`

	rows, err := db.Pool.Query(ctx, query, params.UserID, params.AuthorID, params.LimitGet, params.LastGetID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []model.UserPhotoPost{}, domain.ErrRepoNotFound
		}
		return []model.UserPhotoPost{}, domain.ErrRepoInternal
	}

	var photoPosts []model.UserPhotoPost
	for rows.Next() {
		var photoPost model.UserPhotoPost

		err := rows.Scan(
			&photoPost.ID, &photoPost.ImageUrl, &photoPost.Title, &photoPost.ShortDesc, &photoPost.Category,
			&photoPost.LikesValue, &photoPost.CommentValue, &photoPost.ViewsValue, &photoPost.CreatedAt, &photoPost.IsLiked,
		)
		if err != nil {
			return []model.UserPhotoPost{}, domain.ErrRepoFailedScan
		}
		photoPosts = append(photoPosts, photoPost)
	}
	return photoPosts, nil
}
