package service

import (
	"context"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
)

type UserReactionService struct {
	repo *repository.UserReactionRepo
}

func NewUserReactionService(repo *repository.UserReactionRepo) *UserReactionService {
	return &UserReactionService{repo: repo}
}

// (s *UserReactionService) Follow - для подписки на пользователя
//
//	ПРИНИМАЕТ:
//	1 - ctx context.Context
//	2 - params *model.Following
//		type Following struct {
//			FollowerID  int64     `json:"follower_id"`  // кто подписался из Handler
//			FollowingID int64     `json:"following_id"` // на кого подписался
//			CreatedAt   time.Time `json:"created_at"`   // auto bd
//			// PRIMARY KEY (follower_id, following_id)
//		}
func (s *UserReactionService) Follow(ctx context.Context, params *model.Following) error {
	if err := s.repo.CreateFollowing(ctx, params); err != nil {
		return err
	}
	return nil
}

func (s *UserReactionService) DeleteFollow(ctx context.Context, params *model.ReqDeleteFollowing) error {
	if err := s.repo.DeleteFollowing(ctx, params); err != nil {
		return err
	}
	return nil
}

func (s *UserReactionService) Like(ctx context.Context, params *model.Like) error {
	// Смотрим допустый ли у нас вообще тип контента
	switch params.ObjectType {
	case
		"blog",
		"post",
		"topic",
		"photo_post":

		// -- Проверка на ошибки по созданию лайка на запись
		if err := s.repo.CreateLike(ctx, params); err != nil {
			return err
		}
		return nil

	default:
		// -- Типа не существует
		return domain.ErrInvalidContentType
	}
}

func (s *UserReactionService) DeleteLike(ctx context.Context, params *model.ReqDeleteLike) error {
	// Смотрим допустый ли у нас вообще тип контента
	switch params.ObjectType {
	case
		"blog",
		"post",
		"topic",
		"photo_post":

		// -- Проверка на ошибки по удаления лайка с записи
		if err := s.repo.DeleteLike(ctx, params); err != nil {
			return err
		}
		return nil

	default:
		// -- Типа не существует
		return domain.ErrInvalidContentType
	}
}

func (s *UserReactionService) Comment(ctx context.Context, params *model.Comment) error {
	// Смотрим допустый ли у нас вообще тип контента
	switch params.ObjectType {
	case
		"blog",
		"post",
		"topic",
		"photo_post":

		// -- Проверка на ошибки по удаления лайка с записи
		if err := s.repo.CreateComment(ctx, params); err != nil {
			return err
		}
		return nil

	default:
		// -- Типа не существует
		return domain.ErrInvalidContentType
	}
}

// ---------------------------------------------------------------------------------------------------

// РЕАЛИЗОВАТЬ ПОТОМ, ТАК КАК СЕЙЧАС ПРОБЛЕМА В ТОМ, ЧТО РЕПО НЕПРАВИЛЬНО РЕАЛИЗОВАН
// func (s *UserReactionService) DeleteComment(ctx context.Context, params *model.ReqDeleteLike) error

// --------------------------------------------------------------------------------------------------/
