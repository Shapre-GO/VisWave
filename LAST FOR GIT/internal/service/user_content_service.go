package service

import (
	"context"
	"mime/multipart"
	domain "viswaveru/domain/error"
	"viswaveru/internal/cloud"
	"viswaveru/internal/helpers"
	"viswaveru/internal/model"
	"viswaveru/internal/repository"
)

type UserContentService struct {
	repo  *repository.UserContentRepo
	cloud *cloud.Storage
}

func NewUserContentService(repo *repository.UserContentRepo, cloud *cloud.Storage) *UserContentService {
	return &UserContentService{
		cloud: cloud,
		repo:  repo,
	}
}

func (s *UserContentService) CreateContent(
	ctx context.Context,
	userID int64,
	fields *model.CreateUserContent,
	file multipart.File,
	header *multipart.FileHeader,
) (*model.GetUserContent, error) {

	// 0 - ПОКА ТОЛЬКО 1 файл оставлю, а так да - можно и несколько грузить будет

	// 1 - Валидация тестовых полей
	if err := validateContentBody(fields); err != nil {
		return nil, err
	}
	// 2 - Валидация тегов
	if err := validateHashtags(fields.HashTags); err != nil {
		return nil, err
	}
	// 3 - Валидация файлов
	if file != nil && header != nil {
		image, err := s.cloud.Upload(ctx, file, header)
		if err != nil {
			return nil, err
		}
		fields.FilesURL = append(fields.FilesURL, image)
	}
	// 4 - Идём в репо
	content, err := s.repo.CreateContent(ctx, userID, fields)
	if err != nil {
		return nil, err
	}
	return content, nil
}

func validateContentBody(fields *model.CreateUserContent) error {
	// 1. Общая валидация заголовка для ВСЕХ типов контента (1-200 символов)
	if !helpers.IsValidLength(fields.Title, 1, 200) {
		return domain.ErrInvalidTitle
	}
	// Безопасно достаем значения из указателей. Если nil — используем пустую строку ""
	var descStr string
	if fields.Description != nil {
		descStr = *fields.Description
	}
	var textStr string
	if fields.TextContent != nil {
		textStr = *fields.TextContent
	}
	// 2. Точечная валидация в зависимости от типа контента
	switch fields.TargetType {
	case "blog":
		// Блог: текст от 0 до 1000 рун
		if !helpers.IsValidLength(textStr, 0, 1000) {
			return domain.ErrBlogTextTooLong
		}
	case "post":
		// Пост: текст строго от 500 до 2000 рун
		if !helpers.IsValidLength(textStr, 500, 2000) {
			return domain.ErrInvalidPostTextLength
		}
	case "topic":
		// Топик: текст от 50 до 300 рун
		if !helpers.IsValidLength(textStr, 50, 300) {
			return domain.ErrInvalidTopicTextLength
		}
	case "pin":
		// Пин: описание от 10 до 300 рун
		if !helpers.IsValidLength(descStr, 10, 300) {
			return domain.ErrInvalidPinDescription
		}
		// У пина не должно быть текстового контента вообще (даже пробелов)
		if !helpers.IsValidLength(textStr, 0, 0) {
			return domain.ErrPinCannotHaveText
		}
	default:
		return domain.ErrInvalidContentType
	}
	return nil
}
func validateHashtags(tags []string) error {
	// 1. Проверяем количество тегов в массиве (не более 3)
	if len(tags) > 3 {
		return domain.ErrTooManyHashtags // Ошибка: максимум 3 тега
	}

	// 2. Проверяем длину каждого конкретного тега (от 2 до 40 символов)
	for _, tag := range tags {
		if !helpers.IsValidLength(tag, 2, 40) {
			return domain.ErrInvalidHashtagLength // Ошибка: длина тега нарушена
		}
	}

	return nil
}

func (s *UserContentService) EditContent(
	ctx context.Context,
	userID int64,
	fields *model.UpdateUserContent,
) (*model.UpdateUserContent, error) {

	// 1 - Валидация данных
	if err := validateUpdateContentBody(fields); err != nil {
		return nil, err
	}
	// 2 - Запрос в БД
	content, err := s.repo.EditContent(ctx, userID, fields)
	if err != nil {
		return nil, err
	}
	return content, nil
}

func validateUpdateContentBody(fields *model.UpdateUserContent) error {
	// 1. Валидация заголовка (проверяем, только если он пришел в запросе)
	if fields.Title != nil {
		if !helpers.IsValidLength(*fields.Title, 1, 200) {
			return domain.ErrInvalidTitle
		}
	}

	// 2. Точечная валидация текста в зависимости от типа контента
	switch fields.TargetType {
	case "blog":
		if fields.TextContent != nil {
			if !helpers.IsValidLength(*fields.TextContent, 0, 1000) {
				return domain.ErrBlogTextTooLong
			}
		}

	case "post":
		if fields.TextContent != nil {
			if !helpers.IsValidLength(*fields.TextContent, 500, 2000) {
				return domain.ErrInvalidPostTextLength
			}
		}

	case "topic":
		if fields.TextContent != nil {
			if !helpers.IsValidLength(*fields.TextContent, 50, 300) {
				return domain.ErrInvalidTopicTextLength
			}
		}

	case "pin":
		if fields.Description != nil {
			if !helpers.IsValidLength(*fields.Description, 10, 300) {
				return domain.ErrInvalidPinDescription
			}
		}
		// У пина не должно быть текста. Если прислали не-nil текст — это ошибка
		if fields.TextContent != nil && !helpers.IsValidLength(*fields.TextContent, 0, 0) {
			return domain.ErrPinCannotHaveText
		}

	default:
		return domain.ErrInvalidContentType
	}

	return nil
}

func (s *UserContentService) DeleteContent(
	ctx context.Context,
	userID int64,
	contentID int64,
) (*int64, error) {

	// 1 - Валидациия
	if contentID == 0 {
		return nil, domain.ErrNotValidID
	}
	// 2 -
	id, err := s.repo.DeleteContent(ctx, userID, contentID)
	if err != nil {
		return nil, err
	}
	return id, nil
}
