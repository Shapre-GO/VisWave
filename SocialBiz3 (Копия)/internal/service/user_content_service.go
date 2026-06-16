package service

import (
	"context"
	"log"
	"mime/multipart"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
	"socialbiz3/internal/service/storage"
)

type UserContentService struct {
	repo    *repository.UserContentRepo
	storage *storage.Storage
}

func NewUserContentService(repo *repository.UserContentRepo, storage *storage.Storage) *UserContentService {
	return &UserContentService{
		repo:    repo,
		storage: storage,
	}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CREATE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// CreateUserBlog создаёт новый блог пользователя.
//
//	Порядок валидации:
//	 1. Заголовок: 10-40 символов, проверка на спам.
//	 2. Контент: 100-3000 символов, проверка на спам.
//	 3. Если передан файл - загрузка в облако, установка ImageUrl.
func (s *UserContentService) CreateUserBlog(ctx context.Context, blog *model.UserBlog, file *multipart.File, header *multipart.FileHeader) error {
	// 1 - Валидация заголовка
	if err := checkStrLen(blog.Title, 10, 40); err != nil {
		return err
	}
	// 2 - Валидация контента
	if err := checkStrLen(blog.Content, 100, 3000); err != nil {
		return err
	}
	// 3 - Загрузка изображения, если есть
	if file != nil {
		publicURL, err := s.storage.Upload(ctx, *file, header)
		if err != nil {
			return err
		}
		blog.ImageUrl = publicURL
	}

	return s.repo.CreateBlog(ctx, blog)
}

// CreateUserPost создаёт новый пост пользователя.
//
//	Порядок валидации:
//	 1. Заголовок: 20–60 символов, проверка на спам.
//	 2. Контент: 100–300 символов, проверка на спам.
//	 3. ShortDesc: если заполнен — 30–150 символов, проверка на спам.
//	 4. Категории: очистка и валидация через checkCategory.
//	 5. Загрузка изображения в облако.
func (s *UserContentService) CreateUserPost(ctx context.Context, post *model.UserPost, file multipart.File, header *multipart.FileHeader) error {
	// 1 - Валидация заголовка
	if err := checkStrLen(post.Title, 20, 60); err != nil {
		return err
	}
	// 2 - Валидация контента
	if err := checkStrLen(post.Content, 100, 300); err != nil {
		return err
	}
	// 3 - Валидация короткого описания (если заполнено)
	if post.ShortDesc != "" {
		if err := checkStrLen(post.ShortDesc, 30, 150); err != nil {
			return err
		}
	}
	// 4 - Очистка и валидация категорий
	categories, err := checkCategory(post.Category)
	if err != nil {
		return err
	}
	post.Category = categories
	// 5 - Загрузка изображения
	publicURL, err := s.storage.Upload(ctx, file, header)
	if err != nil {
		return err
	}
	post.ImageUrl = publicURL

	return s.repo.CreatePost(ctx, post)
}

// CreateUserTopic создаёт новый топик пользователя.
//
//	Порядок валидации:
//	 1. Заголовок: 10–40 символов, проверка на спам.
//	 2. Контент: 30–300 символов, проверка на спам.
//	 3. Категории: очистка и валидация через checkCategory.
func (s *UserContentService) CreateUserTopic(ctx context.Context, userID int64, topic *model.UserTopic) error {
	// 1 - Валидация заголовка
	if err := checkStrLen(topic.Title, 10, 40); err != nil {
		return err
	}
	// 2 - Валидация контента
	if err := checkStrLen(topic.Content, 30, 300); err != nil {
		return err
	}
	// 3 - Очистка и валидация категорий
	categories, err := checkCategory(topic.Category)
	if err != nil {
		return err
	}
	topic.Category = categories
	// 4 - Установка автора
	topic.AuthorID = userID

	return s.repo.CreateTopic(ctx, topic)
}

// CreateUserPhotoPost создаёт новый фотопост пользователя.
//
//	Порядок валидации:
//	 1. Заголовок: 10–40 символов, проверка на спам.
//	 2. ShortDesc: 10–200 символов, проверка на спам.
//	 3. Категории: очистка и валидация через checkCategory.
//	 4. Загрузка изображения в облако.
func (s *UserContentService) CreateUserPhotoPost(ctx context.Context, photoPost *model.UserPhotoPost, file multipart.File, header *multipart.FileHeader) error {
	// 1 - Валидация заголовка
	if err := checkStrLen(photoPost.Title, 10, 40); err != nil {
		log.Print("CreateUserPhotoPost 1 - ", err)
		return err
	}
	// 2 - Валидация короткого описания
	if err := checkStrLen(photoPost.ShortDesc, 10, 200); err != nil {
		log.Print("CreateUserPhotoPost 2 - ", err)
		return err
	}
	// 3 - Очистка и валидация категорий
	categories, err := checkCategory(photoPost.Category)
	if err != nil {
		log.Print("CreateUserPhotoPost 3 - ", err)
		return err
	}
	photoPost.Category = categories
	// 4 - Загрузка изображения
	publicURL, err := s.storage.Upload(ctx, file, header)
	if err != nil {
		return err
	}
	photoPost.ImageUrl = publicURL

	return s.repo.CreatePhotoPost(ctx, photoPost)
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// FEED получение контента (Посты, топики, фотопосты с логикой рекомендаций или что-то типо того, короч придумать)
