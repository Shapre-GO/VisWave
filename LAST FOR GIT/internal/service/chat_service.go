package service

import (
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"
	"viswaveru/internal/repository"

	"context"
)

type ChatService struct {
	repo *repository.ChatRepo
}

func NewChatService(repo *repository.ChatRepo) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) GetMessages(
	ctx context.Context,
	userID int64,
	chatID int64,
	lastGet int64,
) ([]*model.GetMessage, error) {
	if lastGet < 0 {
		return nil, domain.ErrNotValidLastMessageID
	}
	return s.repo.GetMessages(ctx, userID, chatID, lastGet)
}
