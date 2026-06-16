package repository

import (
	"context"
	"errors"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/jackc/pgx/v5"
)

type OrganizationRepo struct {
}

func NewOrganizationRepo() *OrganizationRepo {
	return &OrganizationRepo{}
}

func (r *OrganizationRepo) CreateOrganization(ctx context.Context, params *model.CreateOrganization) (int64, error) {

	var orgID int64
	err := db.Pool.QueryRow(ctx, `

		WITH create_org AS(
			INSERT INTO organizations (org_name)
			SELECT $1
			ON CONFLICT (org_name) DO NOTHING
			RETURNING id AS org_id
		)

		INSERT INTO org_members (org_id, user_id, role)
		SELECT co.org_id, $2, 'owner'
		FROM create_org co
		RETURNING org_id
	`, params.OrgName, params.UserID).Scan(&orgID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || err.Error() == "sql: no rows in result set" {
			return 0, domain.ErrConflictOrgName
		}
		return 0, domain.ErrInternalServer
	}

	return orgID, nil
}

func (r *OrganizationRepo) GetOrgMembership(
	ctx context.Context,
	userID int64,
) ([]model.GetOrgMembership, error) {

	orgList := []model.GetOrgMembership{}

	rows, err := db.Pool.Query(ctx, `
		SELECT 
			om.org_id, 
			o.org_name,
			o.logo_url
		FROM org_members om

		JOIN organizations o 
			ON om.org_id = o.id
		
		WHERE om.user_id = $1
	`, userID)

	if err != nil {
		return orgList, domain.ErrInternalServer
	}

	defer rows.Close()

	for rows.Next() {
		org := model.GetOrgMembership{}

		err := rows.Scan(
			&org.OrgID,
			&org.OrgName,
			&org.LogoUrl,
		)
		if err != nil {
			return orgList, domain.ErrFailedScan
		}

		orgList = append(orgList, org)
	}

	if err = rows.Err(); err != nil {
		return orgList, domain.ErrInternalServer
	}

	return orgList, nil
}
