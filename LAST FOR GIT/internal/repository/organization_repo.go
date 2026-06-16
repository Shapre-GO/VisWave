package repository

import (
	"context"
	"errors"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrganizationRepo struct{ pool *pgxpool.Pool }

func NewOrganizationRepo(pool *pgxpool.Pool) *OrganizationRepo {
	return &OrganizationRepo{pool: pool}
}

func (r *OrganizationRepo) CreateOrganization(
	ctx context.Context,
	userID int64,
) (*model.GetMiniOrganization, error) {

	miniOrg := model.GetMiniOrganization{
		Title:   nil,
		LogoUrl: nil,
	}

	err := r.pool.QueryRow(ctx, `
		WITH check_available AS (
			SELECT 1 FROM organizations
			WHERE creator_id = $1
			LIMIT 1 
		),
		create_org AS(
			INSERT INTO organizations (creator_id)
			SELECT $1
			WHERE NOT EXISTS (SELECT 1 FROM check_available)
			RETURNING id
		)
		INSERT INTO org_members(org_id, user_id, user_role)
		SELECT create_org.id, $1, 'owner'
		FROM create_org
		RETURNING org_id
	`, userID).Scan(&miniOrg.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrConflict
		}
		return nil, domain.ErrInternalServerError
	}
	return &miniOrg, nil
}

// Получаем роль в организации пользователя для сохранение в редис
func (r *OrganizationRepo) GetOrganizationRole(
	ctx context.Context,
	userID int64,
	orgID int64,
) (string, error) {

	var role string
	err := r.pool.QueryRow(ctx, `
		SELECT user_role
		FROM org_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "none", nil
		}
		return "", domain.ErrInternalServerError
	}
	return role, nil
}

func (r *OrganizationRepo) EditOrganizationFields(
	ctx context.Context,
	orgID int64,
	fields *model.UpdateOrganizationFields,
) (*model.UpdateOrganizationFields, error) {
	new := model.UpdateOrganizationFields{
		Title:   fields.Title,
		LogoURL: fields.LogoURL,
	}

	result, err := r.pool.Exec(ctx, `
		UPDATE organizations
		SET 
			unofficial_title = COALESCE($1, unofficial_title),
			logo_url = COALESCE($2, logo_url)
		WHERE id = $3

	`, fields.Title, fields.LogoURL, orgID)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return nil, domain.ErrNotFound
	}
	return &new, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ КАСАТЕЛЬНО ЧАТА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//______________________________________________________________________/

func (r *OrganizationRepo) CreateOrganizationChannel(
	ctx context.Context,
	orgID int64,
	fields *model.CreateOrganizationChannel,
) (*int64, error) {

	var id int64

	err := r.pool.QueryRow(ctx, `
        WITH check_access AS(
            SELECT id FROM organizations
            WHERE id = $1 AND channel_id IS NULL
        ),
        create_channel AS(
            INSERT INTO org_channels (org_id, title, avatar_url)
            SELECT check_access.id, $2, $3
            FROM check_access
            RETURNING id
        )
        UPDATE organizations
        SET channel_id = create_channel.id 
        FROM create_channel
        WHERE organizations.id = $1
        RETURNING organizations.channel_id
    `,
		orgID, fields.Title, fields.AvatarURL).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &id, nil
}

func (r *OrganizationRepo) DeleteOrganizationChannel(
	ctx context.Context,
	orgID int64,
) error {

	result, err := r.pool.Exec(ctx, `
        WITH update_channel AS(
            UPDATE org_channels
            SET org_id = NULL
            WHERE id = (
                SELECT channel_id 
                FROM organizations 
                WHERE id = $1 AND channel_id IS NOT NULL
            )
        )
        UPDATE organizations
        SET channel_id = NULL
        WHERE id = $1
    `, orgID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationRepo) DeleteOrganizationMember(
	ctx context.Context,
	orgID int64,
	params *model.DeleteTargetMember,
) error {

	result, err := r.pool.Exec(ctx, `
        WITH get_chat AS(
            SELECT channel_id
            FROM organizations
            WHERE id = $1 AND channel_id IS NOT NULL
        ),
        del_org_mem AS(
            DELETE FROM org_members
            WHERE org_id = $1 AND user_id = $2 
        )
        UPDATE org_channel_members mem
        SET status = 'kicked'
        FROM get_chat
        WHERE 
            mem.channel_id = get_chat.channel_id
            AND mem.user_id = $2
    `, orgID, params.MemberID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationRepo) GetOrganizationMembers(
	ctx context.Context,
	orgID int64,
	lastGet int64,
) (*model.GetOrganizationMembers, error) {

	objects := model.GetOrganizationMembers{
		Members: make([]model.GetOrgMember, 0),
	}

	rows, err := r.pool.Query(ctx, `
        SELECT 
            org_mem.user_id, org_mem.user_role,
            chat.status, chat.can_write, chat.can_moderate,
            users.login, prof.avatar_url
        FROM org_members org_mem
        JOIN organizations org ON org.id = org_mem.org_id
        LEFT JOIN org_channel_members chat 
            ON chat.channel_id = org.channel_id
            AND chat.user_id = org_mem.user_id
        
        JOIN users ON users.id = org_mem.user_id
        JOIN users_profile prof ON prof.user_id = org_mem.user_id

        WHERE org_mem.org_id = $1 AND ($2 = 0 OR org_mem.user_id < $2)
        ORDER BY org_mem.user_id DESC
        LIMIT 20
    `, orgID, lastGet)

	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		obj := model.GetOrgMember{}

		err := rows.Scan(
			&obj.ID, &obj.Role,
			&obj.ChatStatus, &obj.ChatCanWrite, &obj.ChatCanModerate,
			&obj.Login, &obj.AvatarURL,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}
		objects.Members = append(objects.Members, obj)
	}
	if err := rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	return &objects, nil
}

func (r *OrganizationRepo) EditOrganizationMemberRights(
	ctx context.Context,
	orgID int64,
	params *model.EditTargetMemberAccessRights,
) (*model.EditTargetMemberAccessRights, error) {

	object := model.EditTargetMemberAccessRights{}

	err := r.pool.QueryRow(ctx, `
        WITH get_channel AS(
            SELECT 
                org.channel_id AS id,
                org_mem.org_id AS org_id

            FROM org_members org_mem
            JOIN organizations org ON org.id = org_mem.org_id

            WHERE org_mem.org_id = $1 AND org_mem.user_id = $2
        ),
        update_org AS(
            UPDATE org_members om
            SET user_role = COALESCE($3::org_roles_enum, om.user_role)
            FROM get_channel
            WHERE 
                om.org_id = get_channel.org_id
                AND om.user_id = $2
            RETURNING om.user_role 
        ),
        update_channel AS(
            UPDATE org_channel_members ocm
            SET 
                can_write = COALESCE($4, ocm.can_write),
                can_moderate = COALESCE($5, ocm.can_moderate)
            FROM get_channel
            WHERE 
                ocm.channel_id = get_channel.id 
                AND ocm.user_id = $2
            RETURNING 
                ocm.can_write, ocm.can_moderate 
        )
        SELECT
            org_mem.user_role,
            channel_mem.can_write, channel_mem.can_moderate

        FROM get_channel channel
        JOIN org_members org_mem 
            ON org_mem.org_id  = channel.org_id
            AND org_mem.user_id = $2

        LEFT JOIN org_channel_members channel_mem
            ON channel_mem.channel_id = channel.id
            AND channel_mem.user_id   = $2
    `,
		orgID, params.MemberID,
		params.Role, params.ChatCanWrite, params.ChatCanModerate).Scan(
		&object.Role, &object.ChatCanWrite, &object.ChatCanModerate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &object, nil
}

func (r *OrganizationRepo) JoinOrganizationChannel(
	ctx context.Context,
	orgID int64,
	userID int64,
) error {

	result, err := r.pool.Exec(ctx, `
        WITH get_info AS (
            SELECT org.channel_id
            FROM organizations org
            WHERE org.id = $1 
              AND org.channel_id IS NOT NULL
              AND NOT EXISTS (
                  SELECT 1 
                  FROM org_channel_members chan
                  WHERE chan.channel_id = org.channel_id
                    AND chan.user_id = $2
                    AND chan.status = 'kicked'
              )
        )
        INSERT INTO org_channel_members (channel_id, user_id, status)
        SELECT get_info.channel_id, $2, 'active'
        FROM get_info

        ON CONFLICT (channel_id, user_id) 
        DO UPDATE SET status = 'active'
    `, orgID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationRepo) InviseOrganizationChat(
	ctx context.Context,
	orgID int64,
	userID int64,
) error {

	result, err := r.pool.Exec(ctx, `
        WITH get_chat AS(
            SELECT channel_id
            FROM organizations
            WHERE id = $1 AND channel_id IS NOT NULL
        )
        UPDATE org_channel_members
        SET status = 'invisible'
        FROM get_chat
        WHERE channel_id = get_chat.channel_id AND user_id = $2
    `, orgID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
