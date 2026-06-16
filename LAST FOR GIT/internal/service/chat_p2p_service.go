package service

import (
	"context"
	"time"
	domain "viswaveru/domain/error"
	"viswaveru/internal/cloud"
	"viswaveru/internal/model"
	"viswaveru/internal/redis_repo"
	"viswaveru/internal/repository"
)

type ChatP2PService struct {
	repo      *repository.ChatP2PRepo
	redisRepo *redis_repo.CompactChatCache
	cloud     *cloud.Storage
}

func NewChatP2PService(
	repo *repository.ChatP2PRepo,
	cloud *cloud.Storage,
	redisRepo *redis_repo.CompactChatCache,
) *ChatP2PService {
	return &ChatP2PService{
		cloud:     cloud,
		repo:      repo,
		redisRepo: redisRepo,
	}
}

// Права доступа в редисе для P2P
const (
	P2PNoAccess = 0
	P2PAccess   = 1
)

func (s *ChatP2PService) CreateChat(
	ctx context.Context,
	userID int64,
	fields *model.CreateChatP2P,
) (*model.GetChatP2P, error) {
	// 1 - Валидация
	if fields.UserID == 0 {
		return nil, domain.ErrNotValidID
	}
	if fields.TextContent == "" {
		return nil, domain.ErrInvalidContent
	}
	// 2 - Обращение в БД
	chat, err := s.repo.CreateChat(ctx, userID, fields)
	if err != nil {
		return nil, err
	}
	// 3 - Сохранение в редис
	_ = s.redisRepo.GrantLevel(ctx, userID, chat.ChatID, 1)        // Текуший участник
	_ = s.redisRepo.GrantLevel(ctx, fields.UserID, chat.ChatID, 1) // Собеседник

	return chat, nil
}

func (s *ChatP2PService) GetAccessToChatForRedis(
	ctx context.Context,
	userID int64,
	chatID int64,
) error {
	// 1 - Проверяем кеш редиса
	level, err := s.redisRepo.GetUserLevel(ctx, userID, chatID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	// 2 - В случае если кеш есть и нет доступа
	if level == P2PNoAccess {
		return domain.ErrNotAccess
	}
	// 3 - В случае если кеша нет
	if level < 0 {
		updateLvl, err := s.repo.GetAccessToChatForRedis(ctx, userID, chatID)
		if err != nil {
			return err
		}
		_ = s.redisRepo.GrantLevel(ctx, userID, chatID, updateLvl)
		// Проверяем доступ из нового кеша
		if updateLvl <= P2PNoAccess {
			return domain.ErrNotAccess
		}
		return nil
	}
	return nil
}

func (s *ChatP2PService) AddMessage(
	ctx context.Context,
	userID int64,
	fields *model.SendMessage,
) (*model.GetMessage, error) {
	// 1 - Validate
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

func (s *ChatP2PService) DeleteMessage(
	ctx context.Context,
	userID int64,
	messageID int64,
) (*model.WebSocketDeletedMessage, error) {
	// 1- Validate MessageID
	if messageID == 0 {
		return nil, domain.ErrNotValidID
	}
	// 2 - Join to Repository to delete message and get @ChatID & @MessageID
	deleted, err := s.repo.DeleteMessage(ctx, userID, messageID)
	if err != nil {
		return nil, err
	}
	return deleted, nil
}

func (s *ChatP2PService) GetP2PChat(
	ctx context.Context,
	userID int64,
	chatID int64,
) (*model.GetChatP2P, error) {
	if chatID == 0 {
		return nil, domain.ErrNotValidID
	}
	if err := s.GetAccessToChatForRedis(ctx, userID, chatID); err != nil {
		return nil, err
	}
	return s.repo.GetP2PChat(ctx, userID, chatID)
}
