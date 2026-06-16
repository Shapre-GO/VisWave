package repo

import (
	"context"
	"errors"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/helpers"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
)

type OrganizationRepo struct{}

func NewOrganizationRepo() *OrganizationRepo {
	return &OrganizationRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ УПРАВЛЕНИЕ ОРГАНИЗАЦИЕЙ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОРГАНИЗАЦИЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) CreateOrganization(
	ctx context.Context,
	userID int64,
	orgFields *model.CreateOrganization,
) (model.GetOrganizationPanel, error) {

	panel := model.GetOrganizationPanel{
		Structures: make([]model.GetOrgStructure, 0),
	}
	newOrg := model.GetOrganization{
		LogoURL:       nil,
		ChatID:        nil,
		CountMember:   1,
		OfficialTitle: nil,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH create_org AS(
			INSERT INTO organizations (unofficial_title, creator_id)
			VALUES ($1, $2)
			RETURNING id, unofficial_title, status, creator_id, created_at
		),
		create_member AS(
			INSERT INTO org_members (org_id, user_id, user_role)
			SELECT create_org.id, create_org.creator_id, 'owner'
			FROM create_org
			RETURNING 1
		)
		SELECT 
			co.id, co.unofficial_title, co.status, co.creator_id, co.created_at,
			'owner' AS auser_role, org_roles.permissions
		FROM create_org co
		JOIN org_roles ON org_roles.active_role = 'owner'
		CROSS JOIN create_member
	`, orgFields.UnofficialTitle, userID).Scan(
		&newOrg.ID, &newOrg.UnofficialTitle, &newOrg.Status, &newOrg.CreatorID, &newOrg.CreatedAt,
		&newOrg.UserRole, &newOrg.UserPermissions,
	)
	if err != nil {
		return panel, domain.ErrInternalServerError
	}
	panel.Organization = newOrg

	return panel, nil
}

func (r *OrganizationRepo) GetOrganizationMembers(
	ctx context.Context,
	userID int64,
	orgID int64,
	limitGet int64,
	lastGet int64,
) ([]model.GetUserWithRole, error) {

	// Заранее выделяем память под слайс на основе лимита
	users := make([]model.GetUserWithRole, 0, limitGet)

	rows, err := db.Pool.Query(ctx, `
        WITH check_rights AS (
            SELECT 1 FROM org_members
            WHERE org_members.org_id = $1 AND org_members.user_id = $2
        )
        SELECT 
            mem.org_id, 
            mem.user_id, 
            mem.user_name, 
            mem.user_role AS new_role, 
            u.login, 
            files.url
        FROM org_members mem
        JOIN users u ON u.id = mem.user_id
        JOIN users_profile prof ON prof.user_id = mem.user_id
        LEFT JOIN public_files files ON files.id = prof.avatar_id
        WHERE 
            mem.org_id = $1 
            AND mem.user_id > $4 -- 🌟 Пагинация по курсору (быстрее, чем OFFSET)
            AND EXISTS (SELECT 1 FROM check_rights)
        ORDER BY mem.user_id ASC -- 🌟 Сортировка обязательна для курсора
        LIMIT $3
    `, orgID, userID, limitGet, lastGet)

	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close() // 🌟 Обязательно закрываем rows в проде для предотвращения утечек пула

	for rows.Next() {
		var u model.GetUserWithRole
		err := rows.Scan(
			&u.TargetID, &u.UserID, &u.UserName, &u.UserRole,
			&u.UserLogin, &u.UserAvatarURL,
		)
		if err != nil {
			return nil, domain.ErrInternalServerError
		}
		users = append(users, u)
	}

	// Проверяем, не прервался ли цикл из-за ошибки базы данных
	if err = rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}

	return users, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СТРУКТУРЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) CreateStructure(
	ctx context.Context,
	userID int64,
	strFields *model.CreateOrgStructure,
) (model.GetOrgStructure, error) {

	newStr := model.GetOrgStructure{
		ChatID: nil,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_members
			JOIN org_roles ON org_roles.active_role = org_members.user_role
			WHERE 
				org_members.org_id = $1 AND org_members.user_id = $2
				AND (org_roles.permissions ->> 'can_create_structure')::boolean
		),
		create_structure AS(
			INSERT INTO org_structures (org_id, title, types)
			SELECT $1, $3, $4
			FROM check_rights
			RETURNING id, org_id, title, types, created_at
		),
		create_member AS(
			INSERT INTO org_structures_members (structure_id, user_id, user_role)
			SELECT str.id, $2, 'member'
			FROM create_structure str
			WHERE str.types = 'private'
			RETURNING 1
		)
		SELECT 
			str.id, str.org_id, str.title, str.types, str.created_at,
			roles.active_role, roles.permissions
		FROM create_structure str
		JOIN structure_roles roles ON roles.active_role = 'member'
		LEFT JOIN create_member ON TRUE
	`, strFields.OrgID, userID, strFields.Title, strFields.Type).Scan(
		&newStr.ID, &newStr.OrgID, &newStr.Title, &newStr.Type, &newStr.CreatedAt,
		&newStr.UserRole, &newStr.UserPermissions,
	)
	if err != nil {
		return newStr, domain.ErrInternalServerError
	}
	return newStr, nil
}
func (r *OrganizationRepo) GetStructureMembers(
	ctx context.Context,
	userID int64, // Кто запрашивает
	structure_id int64, // ID структуры
	limitGet int64,
	lastGet int64,
) ([]model.GetUserWithRole, error) {

	users := make([]model.GetUserWithRole, 0, limitGet)

	rows, err := db.Pool.Query(ctx, `
        WITH check_rights AS (
            -- Главное правило: Сам запрашивающий должен быть участником этой структуры
            SELECT 1 FROM org_structures_members
            WHERE org_structures_members.structure_id = $1 AND org_structures_members.user_id = $2
        )
        SELECT 
            mem.structure_id, 
            mem.user_id, 
            mem.user_name, 
            mem.user_role AS new_role, 
            u.login, 
            files.url
        FROM org_structures_members mem
        JOIN users u ON u.id = mem.user_id
        JOIN users_profile prof ON prof.user_id = mem.user_id
        LEFT JOIN public_files files ON files.id = prof.avatar_id
        WHERE 
            mem.structure_id = $1 
            AND mem.user_id > $4
            AND EXISTS (SELECT 1 FROM check_rights)
        ORDER BY mem.user_id ASC
        LIMIT $3
    `, structure_id, userID, limitGet, lastGet)

	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		var u model.GetUserWithRole
		err := rows.Scan(
			&u.TargetID, &u.UserID, &u.UserName, &u.UserRole,
			&u.UserLogin, &u.UserAvatarURL,
		)
		if err != nil {
			return nil, domain.ErrInternalServerError
		}
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}

	return users, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СЕКЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) CreateSection(
	ctx context.Context,
	userID int64,
	secFields *model.CreateSection,
) (model.GetOrgSection, error) {

	newSec := model.GetOrgSection{
		ChatID:   nil,
		IsMember: true,
		CanJoin:  false,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_structures_members mem
			JOIN structure_roles roles ON roles.active_role = mem.user_role
			WHERE 
				mem.structure_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_create_section')::boolean
		),
		create_sec AS(
			INSERT INTO org_sections (org_id, structure_id, title, types)
			SELECT $3, $1, $4, $5
			FROM check_rights
			RETURNING id, structure_id, title, types, created_at
		),
		create_mem AS(
			INSERT INTO org_sections_members (section_id, user_id, user_role)
			SELECT sec.id, $2, 'member'
			FROM create_sec sec
			RETURNING 1
		)
		SELECT 
			sec.id, sec.structure_id, sec.title, sec.types, sec.created_at,
			roles.active_role, roles.permissions
		FROM create_sec sec
		JOIN section_roles roles ON roles.active_role = 'member'
		CROSS JOIN create_mem
	`, secFields.StructureID, userID, secFields.OrgID, secFields.Title, secFields.Type).Scan(
		&newSec.ID, &newSec.StructureID, &newSec.Title, &newSec.Type, &newSec.CreatedAt,
		&newSec.UserRole, &newSec.UserPermissions,
	)
	if err != nil {
		return newSec, domain.ErrInternalServerError
	}
	return newSec, nil
}
func (r *OrganizationRepo) GetSectionMembers(
	ctx context.Context,
	userID int64, // Кто запрашивает
	sectionID int64, // ID секции
	limitGet int64,
	lastGet int64,
) ([]model.GetUserWithRole, error) {

	users := make([]model.GetUserWithRole, 0, limitGet)

	rows, err := db.Pool.Query(ctx, `
        WITH check_rights AS (
            -- Главное правило: Сам запрашивающий должен быть участником этой секции
            SELECT 1 FROM org_sections_members
            WHERE org_sections_members.section_id = $1 AND org_sections_members.user_id = $2
        )
        SELECT 
            mem.section_id, 
            mem.user_id, 
            mem.user_name, 
            mem.user_role AS new_role, 
            u.login, 
            files.url
        FROM org_sections_members mem
        JOIN users u ON u.id = mem.user_id
        JOIN users_profile prof ON prof.user_id = mem.user_id
        LEFT JOIN public_files files ON files.id = prof.avatar_id
        WHERE 
            mem.section_id = $1 
            AND mem.user_id > $4
            AND EXISTS (SELECT 1 FROM check_rights)
        ORDER BY mem.user_id ASC
        LIMIT $3
    `, sectionID, userID, limitGet, lastGet)

	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		var u model.GetUserWithRole
		err := rows.Scan(
			&u.TargetID, &u.UserID, &u.UserName, &u.UserRole,
			&u.UserLogin, &u.UserAvatarURL,
		)
		if err != nil {
			return nil, domain.ErrInternalServerError
		}
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}

	return users, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ УПРАВЛЕНИЕ УЧАСТНИКАМИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОРГАНИЗАЦИЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) CreateInviteLink(
	ctx context.Context,
	userID int64,
	paramsLink *model.CreateOrganizationInviteLink,
) (string, error) {

	link := helpers.GenerateHexTokenOld(paramsLink.OrgID)

	result, err := db.Pool.Exec(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_members
			JOIN org_roles ON org_roles.active_role = org_members.user_role
			WHERE 
				org_members.org_id = $1 AND org_members.user_id = $2
				AND (org_roles.permissions ->> 'can_invite_org_member')::boolean
		)
		INSERT INTO org_invite_links (link_hash, org_id, creator_id, expires_at, usage_limit)
		SELECT $3, $1, $2, $4, $5
		FROM check_rights
	`, paramsLink.OrgID, userID, link, paramsLink.ExpiresAt, paramsLink.UsageLimit)

	if err != nil {
		return link, domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return link, domain.ErrNotAccessRights
	}

	return link, nil
}

// Возвращает айди организации в которую вступили
func (r *OrganizationRepo) JoinInviteLink(
	ctx context.Context,
	userID int64,
	inviteLink string,
) (int64, error) {

	var orgID int64

	err := db.Pool.QueryRow(ctx, `
		WITH validate AS(
			SELECT org_id FROM org_invite_links
			WHERE link_hash = $1 AND expires_at > NOW()
		),
		update_count AS(
			UPDATE organizations
			SET count_member = organizations.count_member + 1
			FROM validate
			WHERE organizations.id = validate.org_id
			RETURNING organizations.id AS org_id
		)
		INSERT INTO org_members (org_id, user_id, user_role)
		SELECT update_count.org_id, $2, 'member'
		FROM update_count
		RETURNING org_id
	`, inviteLink, userID).Scan(&orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return orgID, domain.ErrNotFound
		}
		// ДОБАВИТЬ ОТРАБОТКУ ЧТО ПОЛЬЗОВАТЕЛЬ УЖЕ СОСТОИТ!

		return orgID, domain.ErrInternalServerError
	}
	return orgID, nil
}

func (r *OrganizationRepo) EditOrganizationRole(
	ctx context.Context,
	userID int64,
	info *model.EditOrgTargetRole,
) (model.GetUserWithRole, error) {

	user := model.GetUserWithRole{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_members
			JOIN org_roles ON org_roles.active_role = org_members.user_role
			WHERE 
				org_members.org_id = $1 AND org_members.user_id = $2
				AND (org_roles.permissions ->> 'can_manage_roles')::boolean
				AND org_roles.role_rank >= (SELECT role_rank FROM org_roles WHERE active_role = $3)
		),
		up_member AS(
			UPDATE org_members 
			SET user_role = $3
			WHERE 
				org_id = $1 AND user_id = $4
				AND EXISTS(SELECT 1 FROM check_rights)
			RETURNING org_id, user_id, user_name
		)
		SELECT 
			mem.org_id, mem.user_id, mem.user_name, $3 AS new_role, 
			users.login, files.url
		FROM up_member mem
		JOIN users ON users.id = $4
		JOIN users_profile prof ON prof.user_id = $4
		LEFT JOIN public_files files ON files.id = prof.avatar_id
	`, info.TargetID, userID, info.NewUserRole, info.PinnedUserID).Scan(
		&user.TargetID, &user.UserID, &user.UserName, &user.UserRole,
		&user.UserLogin, &user.UserAvatarURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, domain.ErrNotAccessRights
		}
		return user, domain.ErrInternalServerError
	}
	return user, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СТРУКТУРЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) EditStructureRole(
	ctx context.Context,
	userID int64,
	info *model.EditOrgTargetRole,
) (model.GetUserWithRole, error) {

	user := model.GetUserWithRole{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_structures_members mem
			JOIN structure_roles roles ON roles.active_role = mem.user_role
			WHERE 
				mem.structure_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_structure_roles')::boolean
				AND roles.role_rank >= (SELECT role_rank FROM structure_roles WHERE active_role = $3)
			
			UNION ALL 

			SELECT 1 FROM org_structures org_st
			JOIN org_members mem ON mem.org_id = org_st.org_id AND mem.user_id = $2
			JOIN org_roles roles ON roles.active_role = mem.user_role
			WHERE 
				org_st.id = $1 
				AND (roles.permissions ->> 'can_manage_structure_roles')::boolean
		),
		up_member AS(
			UPDATE org_structures_members  
			SET user_role = $3
			WHERE 
				structure_id = $1 AND user_id = $4
				AND EXISTS(SELECT 1 FROM check_rights)
			RETURNING structure_id, user_id, user_name
		)
		SELECT 
			mem.structure_id, mem.user_id, mem.user_name, $3 AS new_role, 
			users.login, files.url
		FROM up_member mem
		JOIN users ON users.id = $4
		JOIN users_profile prof ON prof.user_id = $4
		LEFT JOIN public_files files ON files.id = prof.avatar_id
	`, info.TargetID, userID, info.NewUserRole, info.PinnedUserID).Scan(
		&user.TargetID, &user.UserID, &user.UserName, &user.UserRole,
		&user.UserLogin, &user.UserAvatarURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, domain.ErrNotAccessRights
		}
		return user, domain.ErrInternalServerError
	}
	return user, nil
}

func (r *OrganizationRepo) TransitStructureMember(
	ctx context.Context,
	userID int64,
	info *model.CreateTransitMember,
) (model.GetUserWithRole, error) {

	user := model.GetUserWithRole{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org_members.user_name AS u_name 
			FROM org_structures_members mem
			JOIN structure_roles roles ON roles.active_role = mem.user_role
			JOIN org_structures str ON str.id = mem.structure_id
			JOIN org_members 
				ON org_members.org_id = str.org_id
				AND org_members.user_id = $3
			WHERE 
				mem.structure_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_add_members_to_structure')::boolean
		),
		transit AS(
			INSERT INTO org_structures_members(structure_id, user_id, user_role)
			SELECT $1, $3, 'member'
			FROM check_rights
			RETURNING structure_id, user_id, user_role, 
		)
		SELECT 
			transit.structure_id, transit.user_id, transit.user_role,
			(SELECT u_name FROM check_rights LIMIT 1) AS u_name,
			users.login
		FROM transit
		JOIN users ON users.id = $3
		JOIN users_profile prof ON prof.user_id = $3
		LEFT JOIN public_files files ON files.id = prof.avatar_id

	`, info.TargetID, userID, info.PinnedUserID).Scan(
		&user.TargetID, &user.UserID, &user.UserRole,
		&user.UserName, &user.UserLogin,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, domain.ErrNotAccessRights
		}
		return user, domain.ErrInternalServerError
	}
	return user, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СЕКЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) EditSectionRole(
	ctx context.Context,
	userID int64, //  Это $2 (Админ, который делает запрос)
	info *model.EditOrgTargetRole,
) (model.GetUserWithRole, error) {

	user := model.GetUserWithRole{}

	err := db.Pool.QueryRow(ctx, `
        WITH check_rights AS(
            SELECT 1 FROM org_sections_members mem
            JOIN section_roles roles ON roles.active_role = mem.user_role
            WHERE 
                mem.section_id = $1 AND mem.user_id = $2
                AND (roles.permissions ->> 'can_manage_section_roles')::boolean
                AND roles.role_rank >= (SELECT role_rank FROM section_roles WHERE active_role = $3)
			
			UNION ALL

			SELECT 1 FROM org_sections org_se
			JOIN org_structures_members mem_st 
				ON mem_st.structure_id = org_se.structure_id
				AND mem_st.user_id = $2
			JOIN structure_roles roles_st ON roles_st.active_role = mem_st.user_role

			WHERE 
				org_se.id = $1 
				AND (roles_st.permissions ->> 'can_manage_section_roles')::boolean
        ),
        up_member AS(
            UPDATE org_sections_members  
            SET user_role = $3
            WHERE 
                section_id = $1 AND user_id = $4
                AND EXISTS(SELECT 1 FROM check_rights)
            RETURNING section_id, user_id, user_name
        )
        SELECT 
            mem.section_id, mem.user_id, mem.user_name, $3 AS new_role, 
            users.login, files.url
        FROM up_member mem
        JOIN users ON users.id = $4
        JOIN users_profile prof ON prof.user_id = $4
        LEFT JOIN public_files files ON files.id = prof.avatar_id
    `, info.TargetID, userID, info.NewUserRole, info.PinnedUserID).Scan(
		&user.TargetID, &user.UserID, &user.UserName, &user.UserRole,
		&user.UserLogin, &user.UserAvatarURL,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, domain.ErrNotAccessRights
		}
		return user, domain.ErrInternalServerError
	}
	return user, nil
}

func (r *OrganizationRepo) TransitSectionMember(
	ctx context.Context,
	userID int64,
	info *model.CreateTransitMember,
) (model.GetUserWithRole, error) {

	user := model.GetUserWithRole{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org_members.user_name AS u_name 
			
			FROM org_sections_members mem
			JOIN section_roles roles ON roles.active_role = mem.user_role
			JOIN org_sections sec ON sec.id = mem.section_id
			
			JOIN org_members 
				ON org_members.org_id = sec.org_id
				AND org_members.user_id = $3
			WHERE 
				mem.section_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_add_members_to_section')::boolean
		),
		transit AS(
			INSERT INTO org_sections_members(section_id, user_id, user_role)
			SELECT $1, $3, 'member'
			FROM check_rights
			RETURNING section_id, user_id, user_role
		)
		SELECT 
			transit.section_id, transit.user_id, transit.user_role,
			(SELECT u_name FROM check_rights LIMIT 1) AS u_name,
			users.login, files.url
		FROM transit
		JOIN users ON users.id = $3
		JOIN users_profile prof ON prof.user_id = $3
		LEFT JOIN public_files files ON files.id = prof.avatar_id

	`, info.TargetID, userID, info.PinnedUserID).Scan(
		&user.TargetID, &user.UserID, &user.UserRole,
		&user.UserName, &user.UserLogin,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, domain.ErrNotAccessRights
		}
		return user, domain.ErrInternalServerError
	}
	return user, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ДЕЙСТВИЯ ПАНЕЛИ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПОЛУЧЕНИЕ СТАРТОВОЙ ПАНЕЛИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationRepo) GetOrganizationPanel(
	ctx context.Context,
	userID int64,
	orgID int64,
) (model.GetOrganizationPanel, error) {

	///‾‾‾‾‾‾ ЗАПРОСЫ КОТОРЫЕ ИСПОЛЬЗУЮТСЯ В ФУНКЦИИ ‾‾‾‾‾‾‾/
	//_____________________________________________________/

	// --- получение тела организации (инфа + аватарка)
	query_get_body := `
		SELECT 
			mem.org_id, mem.user_role,
			roles.permissions,
			org.unofficial_title, org.count_member, org.channel_id,
			org.official_title, org.status, org.creator_id, org.created_at,
			files.url AS logo_url
		FROM org_members mem
		JOIN org_roles roles ON roles.active_role = mem.user_role
		JOIN organizations org ON org.id = mem.org_id
		LEFT JOIN public_files files ON files.id = org.logo_id

		WHERE mem.org_id = $1 AND mem.user_id = $2
	`
	// --- получение структур организации в зависимости от прав пользователя
	query_get_structures := `
		WITH check_rights AS(
			SELECT 1 FROM org_members mem
			JOIN org_roles roles ON roles.active_role = mem.user_role
			WHERE 
				mem.org_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'free_join_to_structures')::boolean
		)
		-- Если есть админские права, то показать все структуры 
		SELECT 
			org_st.id, org_st.org_id, org_st.title, org_st.types, 
			org_st.created_at, org_st.channel_id,
			roles.user_role, roles.permissions,
			(roles.active_role IS NULL) AS can_join
		FROM org_structures org_st
		LEFT JOIN org_structures_members mem 
			ON mem.structure_id = org_st.id
			AND mem.user_id = $2
		LEFT JOIN structure_roles roles ON roles.active_role = mem.user_role

		WHERE org_st.org_id = $1 AND EXISTS(SELECT 1 FROM check_rights)

		UNION ALL

		-- Если обычный пользователь, то выбрать публичные структуры и те в которых состоит
		SELECT 
			org_st.id, org_st.org_id, org_st.title, org_st.types, 
			org_st.created_at, org_st.channel_id,
			roles.user_role, roles.permissions,
			FALSE AS can_join -- Просто кнопка у обычных клиентов её нет
		FROM org_structures org_st
		LEFT JOIN org_structures_members mem 
			ON mem.structure_id = org_st.id
			AND mem.user_id = $2
		LEFT JOIN structure_roles roles ON roles.active_role = mem.user_role
		WHERE 
			org_st.org_id = $1 AND NOT EXISTS(SELECT 1 FROM check_rights)
			AND (mem.user_id IS NOT NULL OR org_st.types = 'public')

	`
	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ФОРМИРОВАНИЕ ЗАПРОСА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_____________________________________________________/

	// ОБЩАЯ СТРУКТУРА ДЛЯ ПАРСИНГА КОНТЕНТА ТУДА
	panel := model.GetOrganizationPanel{
		Structures: make([]model.GetOrgStructure, 0),
	}
	body := model.GetOrganization{}
	structures := []model.GetOrgStructure{}

	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	batch.Queue(query_get_body, orgID, userID)
	batch.Queue(query_get_structures, orgID, userID)

	br := db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ЧТЕНИЕ ЗАПРОСА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_____________________________________________________/

	// === Читаем @query_get_body ..................
	err := br.QueryRow().Scan(
		&body.ID, &body.UserRole, &body.UserPermissions,
		&body.UnofficialTitle, &body.CountMember, &body.ChatID,
		&body.OfficialTitle, &body.Status, &body.CreatorID,
		&body.CreatedAt, &body.LogoURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return panel, domain.ErrNotAccessRights
		}
		return panel, domain.ErrInternalServerError
	}
	// === Читаем @query_get_structures ............
	rows, err := br.Query()
	if err != nil {
		return panel, domain.ErrInternalServerError
	}
	for rows.Next() {
		var str model.GetOrgStructure

		err := rows.Scan(
			&str.ID, &str.OrgID, &str.Title, &str.Type,
			&str.CreatedAt, &str.ChatID, &str.UserRole,
			&str.UserPermissions, &str.CanJoin,
		)
		if err != nil {
			return panel, domain.ErrInternalServerError
		}

		structures = append(structures, str)
	}
	if err := rows.Err(); err != nil {
		return panel, domain.ErrInternalServerError
	}

	panel.Organization = body
	panel.Structures = structures

	return panel, nil
}

func (r *OrganizationRepo) GetPanelSections(
	ctx context.Context,
	userID int64,
	structureID int64,
) ([]model.GetOrgSection, error) {

	sections := make([]model.GetOrgSection, 0)

	rows, err := db.Pool.Query(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_structures_members mem_st
			JOIN structure_roles roles ON roles.active_role = mem_st.user_role
			WHERE 
				mem_st.structure_id = $1 AND mem_st.user_id = $2
				AND (roles.permissions ->> 'free_join_to_sections')::boolean
		),
		get_org AS(
			SELECT org_id FROM org_structures WHERE id = $1
		)
		-- В случае если есть админские права, то достать все секции
		SELECT 
			org_se.id, org_se.structure_id, org_se.title, org_se.types,
			org_se.created_at, org_se.channel_id,
			mem_se.user_role, roles.permissions,
			(mem_se.user_id IS NOT NULL) AS is_member,
			(mem_se.user_id IS NULL)     AS can_join
		FROM org_sections org_se

		LEFT JOIN org_sections_members mem_se 
			ON mem_se.section_id = org_se.id
			AND mem_se.user_id = $2
		LEFT JOIN section_roles roles ON roles.active_role = mem_se.user_role

		WHERE 
			org_se.org_id = (SELECT org_id FROM get_org)
			AND org_se.structure_id = $1
			AND EXISTS(SELECT 1 FROM check_rights)

		UNION ALL

		-- В случае если обычный юзер, то достать только те, в которых состоит или они @public || @limited
		SELECT 
			org_se.id, org_se.structure_id, org_se.title, org_se.types,
			org_se.created_at, org_se.channel_id,
			mem_se.user_role, roles.permissions,
			(mem_se.user_id IS NOT NULL) AS is_member,
			FALSE AS can_join
		FROM org_sections org_se

		LEFT JOIN org_sections_members mem_se 
			ON mem_se.section_id = org_se.id
			AND mem_se.user_id = $2
		LEFT JOIN section_roles roles ON roles.active_role = mem_se.user_role

		WHERE 
			org_se.org_id = (SELECT org_id FROM get_org)
			AND org_se.structure_id = $1
			AND NOT EXISTS(SELECT 1 FROM check_rights)
			AND (mem_se.user_id IS NOT NULL OR org_se.types IN('public', 'limited'))
	`, structureID, userID)

	if err != nil {
		return sections, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		var sec model.GetOrgSection

		err := rows.Scan(
			&sec.ID, &sec.StructureID, &sec.Title, &sec.Type, &sec.CreatedAt,
			&sec.ChatID, &sec.UserRole, &sec.UserPermissions,
			&sec.IsMember, &sec.CanJoin,
		)
		if err != nil {
			return sections, domain.ErrInternalServerError
		}
		sections = append(sections, sec)
	}
	if err := rows.Err(); err != nil {
		return sections, domain.ErrInternalServerError
	}
	return sections, nil
}
