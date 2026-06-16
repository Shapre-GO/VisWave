package repository

import (
	"context"
	"errors"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserContentRepo struct{ pool *pgxpool.Pool }

func NewUserContentRepo(pool *pgxpool.Pool) *UserContentRepo {
	return &UserContentRepo{pool: pool}
}

func (r *UserContentRepo) CreateContent(
	ctx context.Context,
	userID int64,
	fields *model.CreateUserContent,
) (*model.GetUserContent, error) {
	content := model.GetUserContent{
		IsAuthor:      true,
		IsLiked:       false,
		CountLikes:    0,
		CountComments: 0,
	}
	if fields.FilesURL == nil {
		content.FilesURLS = make([]string, 0)
	}
	if fields.HashTags == nil {
		content.HashTags = make([]string, 0)
	}
	err := r.pool.QueryRow(ctx, `
		WITH create_content AS(
			INSERT INTO users_content (author_id, target_type, title, description, text_content)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, created_at
		),
		upload_files AS NOT MATERIALIZED(
			INSERT INTO user_content_files(content_id, file_url)
			SELECT create_content.id, x.file_url
			FROM UNNEST($6::text[]) AS x(file_url)
			CROSS JOIN create_content
		),
		create_hastags AS NOT MATERIALIZED(
			INSERT INTO hashtags (tag)
			SELECT hashtag
			FROM UNNEST($7::text[]) AS x(hashtag)
			ON CONFLICT(tag) DO NOTHING 
		),
		tag_kit_content AS NOT MATERIALIZED(
			INSERT INTO user_content_hashtags(content_id, hashtag_tag)
			SELECT create_content.id, x.hashtag
			FROM UNNEST($7::text[]) AS x(hashtag)
			CROSS JOIN create_content
		)
		SELECT id, created_at
		FROM create_content
	`,
		userID, fields.TargetType, fields.Title, fields.Description, fields.TextContent,
		fields.FilesURL, fields.HashTags).Scan(&content.ID, &content.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &content, nil
}

func (r *UserContentRepo) EditContent(
	ctx context.Context,
	userID int64,
	fields *model.UpdateUserContent,
) (*model.UpdateUserContent, error) {

	content := model.UpdateUserContent{}

	err := r.pool.QueryRow(ctx, `
		UPDATE users_content
		SET
			title = COALESCE($4, title),
			description = COALESCE($5, description),
			text_content = COALESCE($6, text_content)
		WHERE id = $1 AND author_id = $2 AND target_type = $3
		RETURNING id, title, description, text_content
	`,
		fields.ContentID, userID, fields.TargetType, fields.Title, fields.Description, fields.TextContent).Scan(
		&content.ContentID, &content.Title, &content.Description, &content.TextContent,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &content, nil
}

func (r *UserContentRepo) DeleteContent(
	ctx context.Context,
	userID int64,
	contentID int64,
) (*int64, error) {

	var deletedID int64

	err := r.pool.QueryRow(ctx, `

		WITH check_access AS(
			SELECT files.file_url AS file_url
			FROM users_content
			JOIN user_content_files files ON files.content_id = users_content.id
			WHERE users_content.id = $1 AND users_content.author_id = $2
		),
		upload_files AS NOT MATERIALIZED(
			INSERT INTO deleted_public_files(url)
			SELECT check_access.file_url
			FROM check_access 
		),
		delete_content AS(
			DELETE FROM users_content
			WHERE id = $1 AND author_id = $2
			RETURNING id
		)
		SELECT id FROM delete_content
	`, contentID, userID).Scan(&deletedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &deletedID, nil
}
