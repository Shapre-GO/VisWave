package repository

import (
	"context"
	"errors"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrganizationStructureRepo struct{ pool *pgxpool.Pool }

func NewOrganizationStructureRepo(pool *pgxpool.Pool) *OrganizationStructureRepo {
	return &OrganizationStructureRepo{pool: pool}
}

func (r *OrganizationStructureRepo) CreateOrganizationStructure(
	ctx context.Context,
	orgID int64,
	fields *model.CreateOrganizationStructure,
) (*model.GetOrganizationStructure, error) {

	object := model.GetOrganizationStructure{}

	err := r.pool.QueryRow(ctx, `
		INSERT INTO org_structures(org_id, title, types)
		VALUES $1, $2, $3
		RETURNING id, title, type
	`, orgID, fields.Title, fields.Type).Scan(&object.ID, &object.Title, &object.Type)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	return &object, nil
}

func (r *OrganizationStructureRepo) GetStructureRole(
	ctx context.Context,
	userID int64,
	structureID int64,
) (*string, error) {

	var role string

	err := r.pool.QueryRow(ctx, `
		SELECT 
			CASE
				WHEN str_mem.user_role IS NOT NULL THEN str_mem.user_role
				WHEN org_mem.user_id IS NOT NULL AND org_str.types = 'public' THEN 'member'
				ELSE 'none'
			END AS user_role
					
		FROM org_structures org_str
		LEFT JOIN org_members org_mem 
			ON org_mem.org_id = org_str.org_id
			AND org_mem.user_id = $2
		LEFT JOIN org_structures_members str_mem 
			ON str_mem.structure_id = org_str.id
			AND str_mem.user_id = $2
		WHERE org_str.id = $1

	`, structureID, userID).Scan(&role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &role, nil
}

func (r *OrganizationStructureRepo) DeleteStructure(
	ctx context.Context,
	structureID int64,
) error {
	result, err := r.pool.Exec(ctx, `--sql
		DELETE FROM org_structures WHERE id = $1
	`, structureID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationStructureRepo) EditStructure(
	ctx context.Context,
	strutureID int64,
	fields *model.EditOrganizationStructure,
) (*model.EditOrganizationStructure, error) {

	object := model.EditOrganizationStructure{}

	err := r.pool.QueryRow(ctx, `
		UPDATE org_structures
		SET title = COALESCE($2, title)
		WHERE id = $1
		RETURNING title
	`, strutureID, fields.Title).Scan(&object.Title)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &object, nil
}

func (r *OrganizationStructureRepo) CreateStructureChannel(
	ctx context.Context,
	strutureID int64,
	fields *model.CreateStructureChannel,
) (*int64, error) {

	var id int64

	err := r.pool.QueryRow(ctx, `
		WITH check_access AS(
			SELECT org_id FROM org_structures
			WHERE id = $1 AND channel_id IS NULL
		),
		create_channel AS(
			INSERT INTO org_channels (org_id, title, avatar_url)
			SELECT check_access.org_id, $2, $3
			FROM check_access
			RETURNING id
		)
		UPDATE org_structures
		SET channel_id = create_channel.id 
		FROM create_channel
		WHERE org_structures.id = $1
		RETURNING org_structures.channel_id
	`,
		strutureID, fields.Title, fields.AvatarURL).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &id, nil
}
func (r *OrganizationStructureRepo) DeleteStructureChannel(
	ctx context.Context,
	strutureID int64,
) error {

	result, err := r.pool.Exec(ctx, `--sql
		WITH update_channel AS(
			UPDATE org_channels
			SET org_id = NULL
			WHERE id = (
				SELECT channel_id 
				FROM org_structures 
				WHERE id = $1 AND channel_id IS NOT NULL
			)
		)
		UPDATE org_structures
		SET channel_id = NULL
		WHERE id = $1
		
	`, strutureID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// /api/v1/structures/{structure_id}/members/{user_id}
func (r *OrganizationStructureRepo) StructureTransitMember(
	ctx context.Context,
	strutureID int64,
	userID int64,
) (*model.GetOrgMember, error) {

	object := model.GetOrgMember{
		ChatStatus:      nil,
		ChatCanWrite:    nil,
		ChatCanModerate: nil,
	}

	err := r.pool.QueryRow(ctx, `
		WITH check_access AS(
			SELECT 
				org_str.id AS structure_id,
				org_mem.user_id AS user_id

			FROM org_structures org_str
			JOIN org_members org_mem 
				ON org_mem.org_id = org_str.org_id
				AND org_mem.user_id = $2
			WHERE org_str.id = $1
		),
		add_member AS(
			INSERT INTO org_structures_members (structure_id, user_id)
			SELECT ca.structure_id, ca.user_id
			FROM check_access ca
			RETURNING user_id, user_role
		)
		SELECT 
			add_member.user_id, add_member.user_role,
			users.login, prof.avatar_url
		FROM add_member 
		JOIN users ON users.id = add_member.user_id
		JOIN users_profile prof ON prof.user_id = add_member.user_id
	`,
		strutureID, userID).Scan(
		&object.ID, &object.Role, &object.Login, &object.AvatarURL,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.ErrConflict
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &object, nil
}
func (r *OrganizationStructureRepo) DeleteStructureMember(
	ctx context.Context,
	structureID int64,
	params *model.DeleteTargetMember,
) error {

	result, err := r.pool.Exec(ctx, `
		WITH get_chat AS(
			SELECT channel_id
			FROM org_structures
			WHERE id = $1 AND channel_id IS NOT NULL
		),
		del_str_mem AS(
			DELETE FROM org_structures_members
			WHERE structure_id = $1 AND user_id = $2 
		)
		UPDATE org_channel_members mem
		SET status = 'kicked'
		FROM get_chat
		WHERE 
			mem.channel_id = get_chat.channel_id
			AND mem.user_id = $2
		
	`, structureID, params.MemberID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationStructureRepo) GetStructureMembers(
	ctx context.Context,
	strutureID int64,
	lastGet int64,
) (*model.GetStructureMembers, error) {

	objects := model.GetStructureMembers{
		Members: make([]model.GetOrgMember, 0),
	}

	rows, err := r.pool.Query(ctx, `
		SELECT 
			str_mem.user_id, str_mem.user_role,
			chat.status, chat.can_write, chat.can_moderate,
			users.login, prof.avatar_url
		FROM org_structures_members str_mem
		JOIN org_structures str ON str.id = str_mem.structure_id
		-- Достаём права с канала пользователя и состоит ли вообще
		LEFT JOIN org_channel_members chat 
			ON chat.channel_id = str.channel_id
			AND chat.user_id = str_mem.user_id
		
		JOIN users ON users.id = str_mem.user_id
		JOIN users_profile prof ON prof.user_id = str_mem.user_id

		WHERE str_mem.structure_id = $1 AND ($2 = 0 OR str_mem.user_id < $2)
		ORDER BY str_mem.user_id DESC
		LIMIT 20
	`, strutureID, lastGet)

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

func (r *OrganizationStructureRepo) EditStructureMemberRights(
	ctx context.Context,
	strutureID int64,
	params *model.EditTargetMemberAccessRights,
) (*model.EditTargetMemberAccessRights, error) {

	object := model.EditTargetMemberAccessRights{}

	err := r.pool.QueryRow(ctx, `
		WITH get_channel AS(
			SELECT 
				str.channel_id       AS id,
				str_mem.structure_id AS structure_id

			FROM org_structures_members str_mem
			JOIN org_structures str ON str.id = str_mem.structure_id

			WHERE str_mem.structure_id = $1 AND str_mem.user_id = $2
		),
		update_str AS(
			UPDATE org_structures_members osm
			SET user_role = COALESCE($3, osm.user_role)
			FROM get_channel
			WHERE 
				osm.structure_id = get_channel.structure_id
				AND osm.user_id = $2
			RETURNING osm.user_role 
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
			str_mem.user_role,
			channel_mem.can_write, channel_mem.can_moderate

		FROM get_channel channel
		JOIN org_structures_members str_mem 
			ON str_mem.structure_id = channel.structure_id
			AND str_mem.user_id     = $2

		LEFT JOIN org_channel_members channel_mem
			ON channel_mem.channel_id = channel.id
			AND channel_mem.user_id   = $2
		
	`,
		strutureID, params.MemberID,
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

// Как для вступления так и для добавления
func (r *OrganizationStructureRepo) JoinStructureChannel(
	ctx context.Context,
	strutureID int64,
	userID int64,
) error {

	result, err := r.pool.Exec(ctx, `
		WITH get_info AS (
            SELECT str.channel_id
            FROM org_structures str
            WHERE str.id = $1 
              AND str.channel_id IS NOT NULL
              AND NOT EXISTS (
                  SELECT 1 
                  FROM org_channel_members chan
                  WHERE chan.channel_id = str.channel_id
                    AND chan.user_id = $2
                    AND chan.status = 'kicked'
              )
        )
        INSERT INTO org_channel_members (channel_id, user_id, status)
        SELECT get_info.channel_id, $2, 'active'
        FROM get_info

        ON CONFLICT (channel_id, user_id) 
        DO UPDATE SET status = 'active'
	`, strutureID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Скрыть канал у участника (Ну у того кто обратился а не у рандома)
func (r *OrganizationStructureRepo) InviseStructureChat(
	ctx context.Context,
	strutureID int64,
	userID int64,
) error {

	result, err := r.pool.Exec(ctx, `
		WITH get_chat AS(
			SELECT channel_id
			FROM org_structures
			WHERE id = $1 AND channel_id IS NOT NULL
		)
		UPDATE org_channel_members
		SET status = 'invisible'
		FROM get_chat
		WHERE channel_id = get_chat.channel_id AND user_id = $2
	`, strutureID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// func (r *OrganizationStructureRepo)
// func (r *OrganizationStructureRepo)
// func (r *OrganizationStructureRepo)
// func (r *OrganizationStructureRepo)
// func (r *OrganizationStructureRepo)
// func (r *OrganizationStructureRepo)
