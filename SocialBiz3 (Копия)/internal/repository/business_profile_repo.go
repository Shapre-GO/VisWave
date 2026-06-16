package repository

import (
	"context"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
)

type BusinessProfileRepo struct{}

func NewBusinessProfileRepo() *BusinessProfileRepo {
	return &BusinessProfileRepo{}
}

type ReqUpdateBusinessProfile struct {
	UserID    int64  `json:"-"`
	AvatarUrl string `json:"avatar_url"`
	Slogan    string `json:"slogan"`
	Bio       string `json:"bio"`
}

func (r *BusinessProfileRepo) UpdateBusinessProfile(ctx context.Context, params *model.ReqUpdateBusinessProfile) error {
	query := `
		UPDATE business_profiles
		SET 
			avatar_url = COALESCE($1, avatar_url),
			slogan = COALESCE($2, slogan),
			bio = COALESCE($3, bio)
		WHERE org_id = $4
		AND EXISTS (
			SELECT 1 FROM business_members
			WHERE org_id = $4 AND user_id = $5 AND role IN ('owner', 'editor')
		)
	`
	_, err := db.Pool.Exec(ctx, query, params.AvatarUrl, params.Slogan, params.Bio, params.OrgID, params.UserID)
	if err != nil {
		return domain.ErrRepoInternal
	}
	return nil
}
