package service

import (
	"context"
	"mime/multipart"
	"time"
	domain "viswaveru/domain/error"
	"viswaveru/internal/cloud"
	"viswaveru/internal/helpers"
	"viswaveru/internal/model"
	"viswaveru/internal/redis_repo"
	"viswaveru/internal/repository"
)

type ChatChannelService struct {
	repo      *repository.ChatChannelRepo
	redisRepo *redis_repo.CompactChatCache
	cloud     *cloud.Storage
}

func NewChatChannelService(
	repo *repository.ChatChannelRepo,
	cloud *cloud.Storage,
	redisRepo *redis_repo.CompactChatCache,
) *ChatChannelService {
	return &ChatChannelService{
		cloud:     cloud,
		repo:      repo,
		redisRepo: redisRepo,
	}
}

// Права доступа в редисе для Channel
const (
	ChannelNoAccess = 0
	ChannelAccess   = 1
	ChannelWrite    = 2
	ChannelModerate = 3
)

func (s *ChatChannelService) CreateChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateChatChannel,
	fileAvatar multipart.File,
	header *multipart.FileHeader,
) (*model.GetChatChannel, error) {
	// 1 - Validate Fields
	if valid := helpers.IsValidLength(fields.Title, 1, 60); !valid {
		return nil, domain.ErrInvalidTitle
	}
	switch fields.TypeAccess {
	case "public", "private":
	default:
		return nil, domain.ErrInvalidContentType
	}
	// 2 - Check Avatar
	if fileAvatar == nil && header != nil {
		avatarURL, err := s.cloud.Upload(ctx, fileAvatar, header)
		if err != nil {
			fields.AvatarURL = &avatarURL
		}
	}
	// 3 - Joined to repo from create new channel&room
	channel, err := s.repo.CreateChannel(ctx, userID, fields)
	if err != nil {
		return nil, err
	}
	// 4 - Save to redis
	_ = s.redisRepo.GrantLevel(ctx, userID, channel.ID, 4)

	return channel, nil
}

// operation (write, manage)
func (s *ChatChannelService) GetAccessToChatForRedis(
	ctx context.Context,
	userID int64,
	chatID int64,
	operationType string,
) error {

	// 1 - Валидация
	if chatID == 0 {
		return domain.ErrNotValidID
	}
	// 2 - Смотрим какой именно уровень нужен для проверки доступа
	minLvl, err := getLvlForOperation(operationType)
	if err != nil {
		return err
	}
	// 3 - Проверяем кэш редиса
	lvl, err := s.redisRepo.GetUserLevel(ctx, userID, chatID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	// -- кеша нет
	if lvl < 0 {
		rights, err := s.repo.GetAccessToChatForRedis(ctx, userID, chatID)
		if err != nil {
			return err
		}
		// Определяем уровень прав. просто от меньшего к большему
		var newLvl int

		if rights == nil {
			newLvl = 0
		}
		if rights != nil {
			newLvl = 1
			if rights.CanWrite {
				newLvl = 2
			}
			if rights.CanModerate {
				newLvl = 3
			}
		}
		lvl = newLvl
		_ = s.redisRepo.GrantLevel(ctx, userID, chatID, newLvl)
	}
	// -- нужные права есть
	if lvl >= minLvl {
		return nil
	}
	// -- права меньше необходимого
	return domain.ErrNotAccess
}

// Возвращает уровень прав который нужен для совершения операции
func getLvlForOperation(operation string) (int, error) {

	switch operation {
	case "read":
		return 1, nil
	case "write":
		return 2, nil
	case "manage":
		return 3, nil
	}
	return 0, domain.ErrInvalidOperationType
}

func (s *ChatChannelService) AddMessage(
	ctx context.Context,
	userID int64,
	fields *model.SendMessage,
) (*model.GetMessage, error) {

	// 1 - Валидация
	if fields.ChatID == 0 {
		return nil, domain.ErrNotValidID
	}
	if fields.TextContent == "" && len(fields.FilesKey) == 0 {
		return nil, domain.ErrInvalidData
	}
	// 2 - Обращение в репо
	message, err := s.repo.AddMessage(ctx, userID, fields)
	if err != nil {
		return nil, err
	}
	message.FilesURL = make([]string, 0, len(fields.FilesKey))
	for _, file := range fields.FilesKey {
		url, err := s.cloud.GetPrivateURL(ctx, file, 15*time.Minute)
		if err != nil {
			continue
		}
		message.FilesURL = append(message.FilesURL, url)
	}
	return message, nil
}

func (s *ChatChannelService) GetChatChannel(
	ctx context.Context,
	userID int64,
	chatID int64,
) (*model.GetChatChannel, error) {
	err := s.GetAccessToChatForRedis(ctx, userID, chatID, "read")
	if err != nil {
		return nil, err
	}
	return s.repo.GetChatChannel(ctx, userID, chatID)
}
