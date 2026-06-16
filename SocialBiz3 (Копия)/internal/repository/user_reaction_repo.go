package repository

import (
	"context"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
)

type UserReactionRepo struct{}

func NewUserReactionRepo() *UserReactionRepo {
	return &UserReactionRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CREATE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/
// ---- query := fmt.Sprintf(`%s`, тут что хотим добавить)

func (r *UserReactionRepo) CreateLike(ctx context.Context, params *model.Like) error {

	query := `
		INSERT INTO likes(fan_id, author_id, object_id, object_type) 
		SELECT $1, $2, $3, $4
		WHERE NOT EXISTS(
			SELECT 1 FROM likes WHERE fan_id = $1 AND object_id = $3 AND object_type = $4
		);
	
		UPDATE users_blog SET likes_value = likes_value + 1
			WHERE id = $3 AND $4 = 'blog';
		UPDATE users_post SET likes_value = likes_value + 1
			WHERE id = $3 AND $4 = 'post';
		UPDATE users_topic SET likes_value = likes_value + 1
			WHERE id = $3 AND $4 = 'topic';
		UPDATE users_photo_post SET likes_value = likes_value + 1
			WHERE id = $3 AND $4 = 'photo_post';
	`

	_, err := db.Pool.Exec(ctx, query, params.FanID, params.AuthorID, params.ObjectID, params.ObjectType)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

func (r *UserReactionRepo) CreateComment(ctx context.Context, params *model.Comment) error {
	query := `
		INSERT INTO comments(fan_id, author_id, object_id, object_type, content) 
		SELECT $1, $2, $3, $4, $5;

		UPDATE users_blog SET comment_value = comment_value + 1
			WHERE id = $3 AND $4 = 'blog';
		UPDATE users_post SET comment_value = comment_value + 1
			WHERE id = $3 AND $4 = 'post';
		UPDATE users_topic SET comment_value = comment_value + 1
			WHERE id = $3 AND $4 = 'topic';
		UPDATE users_photo_post SET comment_value = comment_value + 1
			WHERE id = $3 AND $4 = 'photo_post';
	`

	_, err := db.Pool.Exec(ctx, query, params.FanID, params.AuthorID, params.ObjectID, params.ObjectType, params.Content)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

func (r *UserReactionRepo) CreateFollowing(ctx context.Context, params *model.Following) error {
	query := `
		INSERT INTO following(follower_id, following_id) 
		SELECT $1, $2
		WHERE NOT EXISTS(
			SELECT 1 FROM following WHERE follower_id = $1 AND following_id = $2
		);

		UPDATE users_profile SET count_following = count_following + 1
			WHERE user_id = $1;
		UPDATE users_profile SET count_follower = count_follower + 1
			WHERE user_id = $2;
	`

	_, err := db.Pool.Exec(ctx, query, params.FollowerID, params.FollowingID)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ DELETE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (r *UserReactionRepo) DeleteLike(ctx context.Context, params *model.ReqDeleteLike) error {
	query := `
		DELETE FROM likes
		WHERE fan_id = $1 AND object_id = $2 AND object_type = $3;
		
		UPDATE users_blog SET likes_value = likes_value - 1 
			WHERE id = $2 AND $3 = 'blog';
		UPDATE users_post SET likes_value = likes_value - 1 
			WHERE id = $2 AND $3 = 'post';
		UPDATE users_topic SET likes_value = likes_value - 1 
			WHERE id = $2 AND $3 = 'topic';
		UPDATE users_photo_post SET likes_value = likes_value - 1 
			WHERE id = $2 AND $3 = 'photo_post';
		`

	_, err := db.Pool.Exec(ctx, query, params.FanID, params.ObjectID, params.ObjectType)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

// ТУТ ПОКА НЕПРАВИЛЬНАЯ ЛОГИКА, НУЖНО АЙДИ КОМЕНТА ТАКЖЕ ПЕРЕДАВАТЬ ИНАЧЕ НЕ ПОНЯТНО ЧТО ИМЕННО МЫ УДАЛЯЕМ
func (h *UserReactionRepo) DeleteComment(ctx context.Context, params *model.ReqDeleteComment) error {
	query := `
		DELETE FROM comments
		WHERE fan_id = $1 AND object_id = $2 AND object_type = $3;

		UPDATE users_blog SET comment_value = comment_value - 1 
			WHERE id = $2 AND $3 = 'blog';
		UPDATE users_post SET comment_value = comment_value - 1 
			WHERE id = $2 AND $3 = 'post';
		UPDATE users_topic SET comment_value = comment_value - 1 
			WHERE id = $2 AND $3 = 'topic';
		UPDATE users_photo_post SET comment_value = comment_value - 1 
			WHERE id = $2 AND $3 = 'photo_post';
		`

	_, err := db.Pool.Exec(ctx, query, params.FanID, params.ObjectID, params.ObjectType)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}

func (h *UserReactionRepo) DeleteFollowing(ctx context.Context, params *model.ReqDeleteFollowing) error {
	query := `
		DELETE FROM following
		WHERE follower_id = $1 AND following_id = $2;

		UPDATE users_profile SET count_following = count_following - 1
			WHERE user_id = $1;
		UPDATE users_profile SET count_follower = count_follower - 1
			WHERE user_id = $2;
	`

	_, err := db.Pool.Exec(ctx, query, params.FollowerID, params.FollowingID)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}
