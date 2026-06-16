package service

import (
	"context"
	"mime/multipart"
	domain "viswaveru/domain/error"
	"viswaveru/internal/cloud"
	"viswaveru/internal/model"
	"viswaveru/internal/repository"
)

type UserProfileService struct {
	repo  *repository.UserProfileRepo
	cloud *cloud.Storage
}

func NewUserProfileService(repo *repository.UserProfileRepo, cloud *cloud.Storage) *UserProfileService {
	return &UserProfileService{
		cloud: cloud,
		repo:  repo,
	}
}

func (s *UserProfileService) GetProfile(
	ctx context.Context,
	currentUserID int64,
	findProfileID int64,
) (*model.GetUserProfile, error) {

	if findProfileID == 0 {
		return nil, domain.ErrNotValidID
	}
	prof, err := s.repo.GetProfile(ctx, currentUserID, findProfileID)
	if err != nil {
		return nil, err
	}
	return prof, nil
}
func (s *UserProfileService) EditProfileFields(
	ctx context.Context,
	userID int64,
	fields *model.EditProfileFields,
	fileAvatar multipart.File,
	header *multipart.FileHeader,
) (*model.EditProfileFields, error) {

	if fields == nil {
		fields = &model.EditProfileFields{}
	}
	if fileAvatar != nil && header != nil {
		avatarURL, err := s.cloud.Upload(ctx, fileAvatar, header)
		if err != nil {
			return nil, err
		}
		fields.AvatarURL = &avatarURL
	}
	// Отправляем поля (включая новую ссылку на аватарку, если она есть) в базу данных
	updatedFields, err := s.repo.EditProfileFields(ctx, userID, fields)
	if err != nil {
		return nil, err
	}
	return updatedFields, nil
}

func (s *UserProfileService) GetProfileContent(
	ctx context.Context,
	userID int64,
	profileID int64,
	targetType string,
	lastGet int64,
) (*[]model.GetUserContent, error) {

	// 1 - Validate target type
	switch targetType {
	case
		"blog", "post", "topic", "pin":
	default:
		return nil, domain.ErrInvalidContentType
	}
	// 2 - Validate prof id
	if profileID == 0 {
		return nil, domain.ErrNotValidID
	}
	// 3 - Join to db
	contents, err := s.repo.GetProfileContent(ctx, userID, profileID, targetType, 20, lastGet)
	if err != nil {
		return nil, err
	}
	return contents, nil
}
