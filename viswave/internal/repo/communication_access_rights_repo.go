package repo

import (
	"context"
	"visvawe/internal/model"
)

type CommunicationAccessRightsRepo struct{}

func NewCommunicationAccessRightsRepo() *CommunicationAccessRightsRepo {
	return &CommunicationAccessRightsRepo{}
}

// НЕ ДЛЯ КОМНАТ!!!
func (r *CommunicationAccessRightsRepo) ServiceGetValidChatAndAccessRights(
	ctx context.Context,
	userID int64,
	chatID int64,
) model.AccessRights
