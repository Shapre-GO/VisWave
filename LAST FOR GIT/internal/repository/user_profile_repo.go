package repository

import (
	"context"
	"errors"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserProfileRepo struct{ pool *pgxpool.Pool }

func NewUserProfileRepo(pool *pgxpool.Pool) *UserProfileRepo {
	return &UserProfileRepo{pool: pool}
}

func (r *UserProfileRepo) GetProfile(
	ctx context.Context,
	currentUserID int64,
	findProfileID int64,
) (*model.GetUserProfile, error) {

	prof := model.GetUserProfile{}

	err := r.pool.QueryRow(ctx, `
		SELECT 
			users.id, users.login, users.created_at,
			prof.username, prof.avatar_url, prof.bio,
			prof.count_follower, prof.count_following,
			prof.count_blog, prof.count_post, prof.count_topic, prof.count_pin,
			(users.id = $1) AS is_owner
		FROM users 
		JOIN users_profile prof ON prof.user_id = users.id
		WHERE users.id = $2
	`, currentUserID, findProfileID).Scan(
		&prof.ID, &prof.Login, &prof.CreatedAt,
		&prof.Username, &prof.AvatarURL, &prof.BIO,
		&prof.CountFollower, &prof.CountFollowing,
		&prof.CountBlog, &prof.CountPost, &prof.CountTopic, &prof.CountPin,
		&prof.IsOwner,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &prof, nil
}

func (r *UserProfileRepo) EditProfileFields(ctx context.Context,
	userID int64,
	fields *model.EditProfileFields,
) (*model.EditProfileFields, error) {

	prof := model.EditProfileFields{}

	err := r.pool.QueryRow(ctx, `
		UPDATE users_profile
		SET 
			avatar_url = COALESCE($1, users_profile.avatar_url),
			username = COALESCE($2, users_profile.username),
			bio = COALESCE($3, users_profile.bio)
		WHERE user_id = $4
		RETURNING avatar_url, username, bio
	`, fields.AvatarURL, fields.UserName, fields.BIO, userID).Scan(
		&prof.AvatarURL, &prof.UserName, &prof.BIO,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &prof, nil
}

func (r *UserProfileRepo) GetProfileContent(
	ctx context.Context,
	userID int64,
	profileID int64,
	targetType string,
	limitGet int64,
	lastGet int64,
) (*[]model.GetUserContent, error) {

	contents := make([]model.GetUserContent, 0, limitGet)
	isAuthor := profileID == userID

	rows, err := r.pool.Query(ctx, `
		WITH get_header AS(
			SELECT users.login AS login, prof.avatar_url AS avatar
			FROM users 
			JOIN users_profile prof ON prof.user_id = users.id
			WHERE users.id = $1
		)
		SELECT 
			get_header.login, get_header.avatar,
			content.id, content.author_id, content.target_type,
			content.title, content.description, content.text_content,
			content.count_like, content.count_comment, content.created_at,
			(likes.user_id IS NOT NULL) AS user_liked,
			COALESCE(array_agg(DISTINCT files.file_url) FILTER (WHERE files.file_url IS NOT NULL), '{}') AS files_urls,
			COALESCE(array_agg(DISTINCT tags.hashtag_tag) FILTER (WHERE tags.hashtag_tag IS NOT NULL), '{}') AS tags
		FROM users_content content
		CROSS JOIN get_header 
		LEFT JOIN users_content_likes likes 
			ON likes.content_id = content.id
			AND likes.user_id = $5
		LEFT JOIN user_content_files files ON files.content_id = content.id
		LEFT JOIN user_content_hashtags tags ON tags.content_id = content.id
		WHERE 
			content.author_id = $1 AND content.target_type = $2
			AND (content.id < $3 OR $3 = 0)
		-- Пришлось писать так ибо у нас некоторые данные из CTE блока
		GROUP BY content.id, get_header.login, get_header.avatar, likes.user_id
		ORDER BY content.id DESC
		LIMIT $4
	`, profileID, targetType, lastGet, limitGet, userID)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		content := model.GetUserContent{
			IsAuthor: isAuthor,
		}

		err := rows.Scan(
			&content.AuthorLogin, &content.AuthorAvatarURL,
			&content.ID, &content.AuthorID, &content.TargetType,
			&content.Title, &content.Description, &content.TextContent,
			&content.CountLikes, &content.CountComments, &content.CreatedAt,
			&content.IsLiked,
			&content.FilesURLS,
			&content.HashTags,
		)
		if err != nil {
			return nil, domain.ErrInternalServerError
		}
		contents = append(contents, content)
	}
	if err := rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	return &contents, nil
}
