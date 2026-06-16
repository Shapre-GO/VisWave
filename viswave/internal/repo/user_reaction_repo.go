package repo

import (
	"context"
	"errors"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
)

type UserReactionRepo struct{}

func NewUserReactionRepo() *UserReactionRepo {
	return &UserReactionRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПОЛЬЗОВАТЕЛЬСКИХ РЕАКЦИЙ НА КОНТЕНТ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ LIKES МЕТОДЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾ LIKES CONTENT ‾‾‾‾‾‾‾‾‾‾/
//____________________________________/

func (r *UserReactionRepo) SetContentLike(
	ctx context.Context,
	contentID int64,
	userID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		WITH set_like AS(
			INSERT INTO users_content_likes(content_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT(content_id, user_id) DO NOTHING
			RETURNING content_id AS where_set_id
		)
		UPDATE users_content 
		SET count_like = users_content.count_like + 1
		FROM set_like
		WHERE users_content.id = set_like.where_set_id
	`, contentID, userID)

	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrFailedLikeConflict
	}

	return nil
}

func (r *UserReactionRepo) DeleteContentLike(
	ctx context.Context,
	contentID int64,
	userID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		WITH delete_like AS(
			DELETE FROM users_content_likes
			WHERE content_id = $1 AND user_id = $2
			RETURNING content_id AS where_deleted_id
		)
		UPDATE users_content
		SET count_like = users_content.count_like - 1
		FROM delete_like
		WHERE users_content.id = delete_like.where_deleted_id
	`, contentID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrFailedLikeConflict
	}
	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾ LIKES COMMENT ‾‾‾‾‾‾‾‾‾‾/
//____________________________________/

func (r *UserReactionRepo) SetCommentLike(
	ctx context.Context,
	commentID int64,
	userID int64,
) (model.AuthorLiked, error) {

	var authorLiked model.AuthorLiked

	err := db.Pool.QueryRow(ctx, `
		WITH create_like AS(
			INSERT INTO users_content_comments_likes(comment_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT (comment_id, user_id) DO NOTHING
			RETURNING comment_id AS where_set_id
		),
		check_author AS(
			SELECT 
				(users_content.author_id = $2) as author_liked,
				users_content_comments.id AS original_comment_id
			FROM create_like
			  JOIN users_content_comments ucc ON ucc.id = create_like.where_set_id
			  JOIN users_content ON users_content.id = ucc.content_id
		),
		set_author_like AS(
			UPDATE users_content_comments ucc
			SET 
				author_liked = (
					CASE -- Проверка что именно автор, иначе не трогаем
						WHEN ca.author_liked = TRUE THEN TRUE
						ELSE ucc.author_liked
					END
				),
				count_likes = ucc.count_likes + 1
			FROM check_author ca
			WHERE ucc.id = ca.original_comment_id
			RETURNING ucc.author_liked 
		)
		SELECT author_liked FROM set_author_like

	`, commentID, userID).Scan(&authorLiked)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return authorLiked, domain.ErrFailedLikeConflict
		}
		return authorLiked, domain.ErrInternalServerError
	}
	return authorLiked, nil
}

func (r *UserReactionRepo) DeleteCommentLike(
	ctx context.Context,
	commentID int64,
	userID int64,
) (model.AuthorLiked, error) {

	var authorLiked model.AuthorLiked

	err := db.Pool.QueryRow(ctx, `
		WITH delete_like AS(
			DELETE FROM users_content_comments_likes
			WHERE comment_id = $1 AND user_id = $2
			RETURNING comment_id
		),
		check_author AS(
			SELECT 
				(users_content.author_id = $2) as author_liked,
				users_content_comments.id AS original_comment_id
			FROM create_like
			  JOIN users_content_comments ucc ON ucc.id = create_like.where_set_id
			  JOIN users_content ON users_content.id = ucc.content_id
		),
		delete_author_like AS(
			UPDATE users_content_comments ucc
			SET 
				author_liked = (
					CASE 
						WHEN ca.author_liked = TRUE THEN FALSE
						ELSE ucc.author_liked
					END
				),
				count_likes = ucc.count_likes - 1
			FROM check_author ca
			WHERE ucc.id = ca.original_comment_id
			RETURNING ucc.author_liked 
		)
		SELECT author_liked FROM delete_author_like

	`, commentID, userID).Scan(&authorLiked)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return authorLiked, domain.ErrFailedLikeConflict
		}
		return authorLiked, domain.ErrInternalServerError
	}
	return authorLiked, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ COMMENTS МЕТОДЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

// -- только для создания коментария + апдейт счётчиков. Back ID
func (r *UserReactionRepo) CreateContentComment(
	ctx context.Context,
	userID int64,
	params *model.CreateUserContentComment,
) (model.CommentID, error) {

	var commentID model.CommentID

	err := db.Pool.QueryRow(ctx, `
		WITH create_comment AS(
			INSERT INTO users_content_comments
				(content_id, commentator_id, text_content)
			VALUES ($1, $2, $3)
			RETURNING id, content_id
		),
		ud_content_counter AS(
			UPDATE users_content uc
			SET count_comment = uc.count_comment + 1
			FROM create_comment cc
			WHERE uc.id = cc.content_id
		)
		SELECT id FROM create_comment
	`,
		params.ContentID, userID, params.TextContent).Scan(&commentID)

	if err != nil {
		return commentID, domain.ErrInternalServerError
	}

	return commentID, nil
}

// -- только для создания коментария + апдейт счётчиков. Back ID
func (r *UserReactionRepo) CreateContentCommentResponse(
	ctx context.Context,
	userID int64,
	params *model.CreateUserContentComment,
) (model.CommentID, error) {

	var commentID model.CommentID

	err := db.Pool.QueryRow(ctx, `
		WITH comm_add AS(
			INSERT INTO users_content_comments
				(content_id, commentator_id, parent_id, text_content)
			VALUES ($1, $2, $3, $4)
			RETURNING 
				id, 
				parent_id 
		),
		comm_count AS(
			UPDATE users_content_comments comm_parent
			SET count_response = comm_parent.count_response + 1

			FROM comm_add
			WHERE comm_parent.id = comm_add.parent_id
			
			RETURNING 
				comm_add.id AS created_comment_id,
				comm_parent.content_id AS original_content_id
		),
		content_count AS(
			UPDATE users_content content
			SET count_comment = content.count_comment + 1

			FROM comm_count 
			WHERE content.id = comm_count.original_content_id

			RETURNING comm_count.created_comment_id AS new_comment_id
		)
		SELECT new_comment_id FROM content_count
	`, params.ContentID, userID, params.ParentID, params.TextContent).Scan(&commentID)

	if err != nil {
		return commentID, domain.ErrInternalServerError
	}

	return commentID, nil
}

// -- только для получения ОДНОГО КОНКРЕТНОГО комментария!
func (r *UserReactionRepo) GetSingleContentComment(
	ctx context.Context,
	userID int64,
	commentID int64,
) (model.GetUserContentComment, error) {

	comment := model.GetUserContentComment{}

	err := db.Pool.QueryRow(ctx, `
		SELECT 
			ucc.id, ucc.content_id, ucc.commentator_id, ucc.parent_id, ucc.author_liked, 
			ucc.count_likes, ucc.count_response, ucc.text_content, ucc.is_deleted, ucc.created_at,
			users.login      AS commentator_login,
			public_files.url AS avatar_url,
			(users_content.author_id = $1) AS current_user_author,
			(comm_like.comment_id IS NOT NULL) AS current_user_liked

		FROM users_content_comments ucc

		LEFT JOIN users             ON users.id = ucc.commentator_id
		LEFT JOIN users_profile     ON users_profile.user_id = ucc.commentator_id
		LEFT JOIN public_files ON public_files.id = users_profile.avatar_id
		JOIN users_content     ON users_content.id = ucc.content_id
		LEFT JOIN users_content_comments_likes comm_like 
			ON comm_like.comment_id = ucc.id
			AND comm_like.user_id = $1

		WHERE ucc.id = $2

	`, userID, commentID).Scan(
		&comment.ID, &comment.ContentID, &comment.CommentatorID, &comment.ParentID, &comment.AuthorLiked,
		&comment.CountLikes, &comment.CountResponse, &comment.TextContent, &comment.IsDeleted, &comment.CreatedAt,
		&comment.CommentatorLogin,
		&comment.CommentatorAvatarURL,
		&comment.IsAuthor,
		&comment.IsLiked,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return comment, domain.ErrNotFound
		}
		return comment, domain.ErrInternalServerError
	}
	return comment, nil
}

// === GetQueryContentComment ===
//
//	>> Множественное получение коментариев.
//	...Важно то, что комы обрабатываются как контента как и ответные
func (r *UserReactionRepo) GetQueryContentComment(
	ctx context.Context,
	userID int64,
	contentID int64,
	parentID *int64,
	lastGetID int64,
	getLimit int64,
) ([]model.GetUserContentComment, error) {

	comments := []model.GetUserContentComment{}
	// порядок полей как в модели 1 в 1
	rows, err := db.Pool.Query(ctx, `
		SELECT 
			ucc.id, ucc.content_id, ucc.commentator_id, 
			ucc.parent_id, ucc.author_liked, ucc.count_likes, 
			ucc.count_response, ucc.text_content, ucc.is_deleted, ucc.created_at,
			users.login      AS commentator_login,
			public_files.url AS avatar_url,
			(users_content.author_id = ucc.commentator_id) AS comment_by_author,
			(comm_like.comment_id IS NOT NULL) AS current_user_liked

		FROM users_content_comments ucc

		LEFT JOIN users         ON users.id = ucc.commentator_id
		LEFT JOIN users_profile ON users_profile.user_id = ucc.commentator_id
		LEFT JOIN public_files  ON public_files.id = users_profile.avatar_id
		JOIN users_content      ON users_content.id = ucc.content_id
		LEFT JOIN users_content_comments_likes comm_like
			ON comm_like.comment_id = ucc.id
			AND comm_like.user_id = $1
		
		WHERE 
			ucc.content_id = $2
			AND ( NULLIF($3,0) IS NULL  AND  ucc.parent_id IS NULL  OR  ucc.parent_id = $3 )
			AND (NULLIF($4,0)  IS NULL  OR   ucc.id < $4)
		ORDER BY ucc.id DESC
		LIMIT $5
	`, userID, contentID, parentID, lastGetID, getLimit)

	if err != nil {
		return comments, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		comment := model.GetUserContentComment{}

		err := rows.Scan(
			&comment.ID, &comment.ContentID, &comment.CommentatorID,
			&comment.ParentID, &comment.AuthorLiked, &comment.CountLikes,
			&comment.CountResponse, &comment.TextContent, &comment.IsDeleted, &comment.CreatedAt,
			&comment.CommentatorLogin,
			&comment.CommentatorAvatarURL,
			&comment.IsAuthor,
			&comment.IsLiked,
		)
		if err != nil {
			return comments, domain.ErrFailedToScanComments
		}
		comments = append(comments, comment)
	}
	if err = rows.Err(); err != nil {
		return comments, domain.ErrInternalServerError
	}
	return comments, nil
}

func (r *UserReactionRepo) UpdateContentComment(
	ctx context.Context,
	userID int64,
	params *model.CreateUserContentComment,
)

func (r *UserReactionRepo) DeleteContentComment(
	ctx context.Context,
	userID int64,
	commentID int64,
)
