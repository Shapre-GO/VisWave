package service

import (
	"context"
	"mime/multipart"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
	"socialbiz3/internal/service/storage"
)

type UserProfileService struct {
	repo    *repository.UserProfileRepo
	storage *storage.Storage
}

func NewUserProfileService(repo *repository.UserProfileRepo, storage *storage.Storage) *UserProfileService {
	return &UserProfileService{
		repo:    repo,
		storage: storage,
	}
}

func (s *UserProfileService) UserProfile(ctx context.Context, userID int64) (model.GetUserProfile, error) {
	if userID <= 0 {
		return model.GetUserProfile{}, domain.ErrInvalidUserID
	}

	profileData, err := s.repo.GetUserProfile(ctx, userID)
	if err != nil {
		return model.GetUserProfile{}, err
	}

	return profileData, nil
}

func (s *UserProfileService) UpdateProfileField(ctx context.Context, userID int64, params *model.ReqUpdateUserProfileField) error {
	// Список допустимых полей
	switch params.Field {
	case "username":
		if len(params.Value) > 100 {
			return domain.ErrInvalidUsername
		}
	case "bio":
		if len(params.Value) > 300 {
			return domain.ErrInvalidBio
		}
	// Если нашли недопустимое поле
	default:
		return domain.ErrInvalidField
	}

	// Обращение в репозиторий для обновления записи. Возвращаем @err
	return s.repo.UpdateProfileFields(ctx, userID, params)
}

func (s *UserProfileService) UpdateProfileAvatar(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error) {
	public_url, err := s.storage.Upload(ctx, file, header)
	if err != nil {
		return "", err
	}
	if err := s.repo.UpdateProfileAvatar(ctx, userID, public_url); err != nil {
		return "", err
	}
	return public_url, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Сюда перенести UserProfile --> name refresh to GetUserProfile

func (s *UserProfileService) GetUserProfileBlogs(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserBlog, error) {
	// Максимальная выдача
	params.LimitGet = 10

	blogs, err := s.repo.GetProfileBlogs(ctx, params)
	if err != nil {
		return []model.UserBlog{}, err
	}
	return blogs, nil
}

func (s *UserProfileService) GetUserProfilePosts(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserPost, error) {
	// Максимальная выдача
	params.LimitGet = 10

	posts, err := s.repo.GetProfilePosts(ctx, params)
	if err != nil {
		return []model.UserPost{}, err
	}
	return posts, nil
}

func (s *UserProfileService) GetUserProfileTopics(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserTopic, error) {
	// Максимальная выдача
	params.LimitGet = 25

	topics, err := s.repo.GetProfileTopics(ctx, params)
	if err != nil {
		return []model.UserTopic{}, err
	}
	return topics, nil
}

func (s *UserProfileService) GetUserProfilePhotoPosts(ctx context.Context, params *model.ReqGetProfileContent) ([]model.UserPhotoPost, error) {
	// Максимальная выдача
	params.LimitGet = 10

	photo_posts, err := s.repo.GetProfilePhotoPosts(ctx, params)
	if err != nil {
		return []model.UserPhotoPost{}, err
	}
	return photo_posts, nil
}
