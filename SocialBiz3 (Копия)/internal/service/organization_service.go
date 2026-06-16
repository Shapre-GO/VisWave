package service

import (
	"context"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
)

type OrganizationService struct {
	s_org *repository.OrganizationRepo
}

func NewOrganizationService(s_org *repository.OrganizationRepo) *OrganizationService {
	return &OrganizationService{s_org: s_org}
}

func (s *OrganizationService) CreateOrganization(ctx context.Context, params *model.CreateOrganization) (model.OrgID, error) {

	// 1 - Валидация входных
	if params.OrgName == "" {
		return model.OrgID(0), domain.ErrNotCorrectOrgName
	}
	if params.UserID <= 0 {
		return model.OrgID(0), domain.ErrNotCorrectUserID
	}

	// 2 - Обращаемся в сервис
	orgID, err := s.s_org.CreateOrganization(ctx, params)
	if err != nil {
		return model.OrgID(0), err
	}

	return model.OrgID(orgID), nil
}

func (s *OrganizationService) GetOrgMembership(ctx context.Context, userID int64) ([]model.GetOrgMembership, error) {
	// 1 -
	if userID <= 0 {
		return []model.GetOrgMembership{}, domain.ErrNotCorrectUserID
	}

	// 2 -
	orgList, err := s.s_org.GetOrgMembership(ctx, userID)
	if err != nil {
		return []model.GetOrgMembership{}, err
	}

	return orgList, nil
}
