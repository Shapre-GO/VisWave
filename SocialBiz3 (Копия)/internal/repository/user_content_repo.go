package repository

import (
	"context"
	"log"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/lib/pq"
)

type UserContentRepo struct{}

func NewUserContentRepo() *UserContentRepo {
	return &UserContentRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CREATE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (r *UserContentRepo) CreateBlog(ctx context.Context, params *model.UserBlog) error {
	query := `WITH new_blog AS(
		INSERT INTO users_blog(author_id, image_url, title, content)
		VALUES ($1, $2, $3, $4)
		RETURNING author_id
	), blog_counter AS(
		UPDATE users_profile
		SET count_blogs = count_blogs + 1 
		WHERE user_id = (SELECT author_id FROM new_blog)
		RETURNING count_blogs
	)
	SELECT 1
	`

	_, err := db.Pool.Exec(ctx, query, params.AuthorID, params.ImageUrl, params.Title, params.Content)
	if err != nil {
		log.Print(err)
		return domain.ErrRepoInternal
	}
	return nil
}

func (r *UserContentRepo) CreatePost(ctx context.Context, params *model.UserPost) error {
	query := `WITH new_post AS(
		INSERT INTO users_post(author_id, image_url, title, content, short_desc, category)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING author_id
	), post_counter AS(
		UPDATE users_profile
		SET count_posts = count_posts + 1 
		WHERE user_id = (SELECT author_id FROM new_post)
		RETURNING count_posts
	)
	SELECT 1
	`

	_, err := db.Pool.Exec(ctx, query, params.AuthorID, params.ImageUrl, params.Title, params.Content, params.ShortDesc, pq.Array(params.Category))
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

func (r *UserContentRepo) CreateTopic(ctx context.Context, params *model.UserTopic) error {

	query := `WITH new_topic AS(
		INSERT INTO users_topic(author_id, title, content, category) 
		VALUES ($1, $2, $3, $4)
		RETURNING author_id
	), topic_counter AS(
		UPDATE users_profile
		SET count_topics = count_topics + 1 
		WHERE user_id = (SELECT author_id FROM new_topic)
		RETURNING count_topics
	)
	SELECT 1
	`

	_, err := db.Pool.Exec(ctx, query, params.AuthorID, params.Title, params.Content, pq.Array(params.Category))
	if err != nil {
		log.Print(err)
		return domain.ErrRepoInternal
	}
	return nil
}

func (r *UserContentRepo) CreatePhotoPost(ctx context.Context, params *model.UserPhotoPost) error {
	query := `WITH new_photo_post AS(
		INSERT INTO users_photo_post(author_id, image_url, title, short_desc, category) 
		VALUES ($1, $2, $3, $4, $5)
		RETURNING author_id
	), photo_post_counter AS(
		UPDATE users_profile
		SET count_photo_post = count_photo_post + 1 
		WHERE user_id = (SELECT author_id FROM new_photo_post)
		RETURNING count_photo_post
	)
	SELECT 1
	`

	_, err := db.Pool.Exec(ctx, query, params.AuthorID, params.ImageUrl, params.Title, params.ShortDesc, pq.Array(params.Category))
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ------ ЧТОБЫ НЕ ЗАБЫТЬ, ИБО ФИГ Я ПОТОМ СРАЗУ ВСПОМНЮ ЧТО ЮЗАТЬ
// ---- Потом можно будет добавить сортировку query := fmt.Sprintf(`%s`, тут что хотим добавить) или
// --

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ UPDATE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ DELETE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/
