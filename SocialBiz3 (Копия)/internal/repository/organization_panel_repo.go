package repository

import (
	"context"
	"errors"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type OrganizationPanelRepo struct {
}

func NewOrganizationPanelRepo() *OrganizationPanelRepo {
	return &OrganizationPanelRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО ОРГАНИЗАЦИИ ОСНОВА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ================== Получения шапки организации =================

// Выполняет 2 вещи:
//
//	1 - Достаём роль человека в организации
//	2 - Достаём саму шапку организации
func (r *OrganizationPanelRepo) GetOrganizationInfo(
	ctx context.Context,
	userID int64,
	orgID int64,
) (model.OrganizationInfo, error) {
	orgInfo := model.OrganizationInfo{}

	err := db.Pool.QueryRow(ctx, `
		SELECT 
			org.id, org.org_name, org.logo_url, org.status, org.created_at,
			member.role,
			org_chat.id AS chat_id
		FROM organizations org
		
		JOIN org_members member 
			ON member.org_id = org.id 
			AND member.user_id = $1

		LEFT JOIN org_chat_channels org_chat
			ON org_chat.organization_id = org.id
			AND org_chat.parent_id IS NULL

		WHERE org.id = $2
	`, userID, orgID).Scan(
		&orgInfo.ID, &orgInfo.Name, &orgInfo.LogoUrl, &orgInfo.Status, &orgInfo.CreatedAt,
		&orgInfo.ActiveRole, &orgInfo.ChatID,
	)

	if err != nil {
		return model.OrganizationInfo{}, domain.ErrRepoInternal
	}

	return orgInfo, nil
}

// =================== Операции с пользователями ===================

// Добавление нового пользователя в организацию (НЕ В СЕКЦИЮ ИЛИ СТРУКТУРУ)
func (r *OrganizationPanelRepo) AddOrgMember(
	ctx context.Context,
	params *model.OrgAddMember,
) (model.OrgTargetMember, error) {
	newMember := model.OrgTargetMember{}

	err := db.Pool.QueryRow(ctx, `
		INSERT INTO org_members (org_id, user_id, name, role)
		VALUES ($1, $2, $3, $4)
		RETURNING org_id, user_id, name, role, created_at

	`, params.UserID, params.Name, params.TargetID, params.Role).Scan(
		&newMember.TargetID,
		&newMember.Name,
		&newMember.UserID,
		&newMember.Role,
		&newMember.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503": // Ошибка когда нет ключа пользователя (НЕТ ПОЛЬЗОВАТЕЛЯ КОРОЧЕ, но вообще и на организацию триггерит)
				return model.OrgTargetMember{}, domain.ErrRepoNotFound
			case "23505": // На случай если нарушена уникальность (Пользователь уже в организации)
				return model.OrgTargetMember{}, domain.ErrRepoDuplicate
			}
		}
		return model.OrgTargetMember{}, domain.ErrRepoInternal
	}

	return newMember, nil
}

// Вообще по хорошему сделать как универсалку
// 	1 - в сервисе просто смотрим айдишник из запроса =? айди текущего юзера = Тогда не проверяем права
// 	2 - айдишник не равен тому кого хотят удалить = Проверить права сначала

// Чтобы самому покинуть организацию, тут не важно кто ты, главное чтоб состоял
func (r *OrganizationPanelRepo) LeaveOrganization(
	ctx context.Context,
	userID int64,
	orgID int64,
) error {

	// НЕ РЕАЛИЗОВАНО!
	return nil
}

// ============== Проверка прав текущего пользователя ==============

// Данная функция нужна чтобы достать роли в организации, структуре, секции.
// Это нужно чтобы проверить права в сервисе. Например при добавлении пользователя куда-то
func (r *OrganizationPanelRepo) GetOrgTargetAccessRight(
	ctx context.Context,
	currentUserID int64,
	orgID int64,
	targetID int64,
	targetType string,
) (model.OrgUserAccessRights, error) {

	activeRights := model.OrgUserAccessRights{}

	err := db.Pool.QueryRow(ctx, `
		SELECT 
			om.role AS org_role,
			ostm.role AS structure_role,
			osem.role AS section_role
		
		FROM org_members om 
		
		LEFT JOIN org_structure_members ostm
			ON ostm.user_id = om.user_id
			AND ostm.structure_id = (
				CASE 
					WHEN $2 = 'structure' THEN $1
					WHEN $2 = 'section' THEN (SELECT structure_id FROM org_sections WHERE id = $1)
					ELSE NULL
				END 
			)
		
		LEFT JOIN org_section_members osem
			ON osem.user_id = om.user_id
			AND osem.section_id = $1
			AND $2 = 'section'
		
		WHERE om.user_id = $3 AND om.org_id = $4

	`, targetID, targetType, currentUserID, orgID).Scan(
		&activeRights.OrgRole,
		&activeRights.StructureRole,
		&activeRights.SectionRole,
	)

	if err != nil {
		return model.OrgUserAccessRights{}, domain.ErrRepoInternal
	}

	return activeRights, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО СТРУКТУРАМ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// =================== Создание новой структуры ===================

func (r *OrganizationPanelRepo) CreateOrgStructure(
	ctx context.Context,
	params *model.CreateOrgStructure,
) (model.OrgStructure, error) {
	newStructure := model.OrgStructure{}

	err := db.Pool.QueryRow(ctx, `
		INSERT INTO org_structures (org_id, name, type)
		VALUES ($1, $2, $3)
		RETURNING id, org_id, name, type, created_at
	`, params.OrgID, params.Name, params.Type).Scan(
		&newStructure.ID,
		&newStructure.OrgID,
		&newStructure.Name,
		&newStructure.Type,
		&newStructure.CreatedAt,
	)

	if err != nil {
		return model.OrgStructure{}, domain.ErrRepoInternal
	}

	return newStructure, nil
}

// ============== Получение всех структур для фронта ==============

func (r *OrganizationPanelRepo) GetOrgStructures(
	ctx context.Context,
	userID int64,
	orgID int64,
) ([]model.StructuresWithAllRole, error) {
	structures := []model.StructuresWithAllRole{}

	// Более подробно о логике, ибо забуду:
	rows, err := db.Pool.Query(ctx, `
		SELECT 
			structure.id, structure.org_id, structure.name, structure.type, structure.created_at,
			COALESCE(structure_member.role, 'none') AS structure_role,
			structure_chat.id AS structure_chat_id
		FROM org_structures structure

		
		LEFT JOIN org_structure_members structure_member
			ON structure_member.structure_id = structure.id
			AND structure_member.user_id = $1

		LEFT JOIN org_chat_channels structure_chat
			ON structure_chat.structure_id = structure.id
			AND structure_chat.parent_id IS NULL

		WHERE structure.org_id = $2
	`, userID, orgID)

	if err != nil {
		return nil, domain.ErrRepoInternal
	}
	defer rows.Close()

	for rows.Next() {
		structure := model.StructuresWithAllRole{}

		err := rows.Scan(
			&structure.ID, &structure.OrgID, &structure.Name, &structure.Type, &structure.CreatedAt,
			&structure.StructureRole,
			&structure.ChatID,
		)
		if err != nil {
			return nil, domain.ErrRepoFailedScan
		}

		structures = append(structures, structure)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.ErrRepoInternal
	}

	return structures, nil
}

// =================== Операции с пользователями ===================

func (r *OrganizationPanelRepo) AddStructureMember(
	ctx context.Context,
	params *model.OrgAddMember,
) (model.OrgTargetMember, error) {
	newMember := model.OrgTargetMember{}

	err := db.Pool.QueryRow(ctx, `
		WITH parent_org AS(
			SELECT org_id FROM org_structures WHERE id = $1
		),

		add_to_org AS(
			INSERT INTO org_members (org_id, user_id, name, role)
			SELECT po.org_id, $2, 'New Member', 'member'
			FROM parent_org po
			ON CONFLICT (org_id, user_id) DO UPDATE SET name = org_members.name
			RETURNING user_id, name
		)

		INSERT INTO org_structure_members (structure_id, user_id, role)
		SELECT $1, ato.user_id, $3
		FROM add_to_org ato
		RETURNING structure_id, user_id, role, created_at, (SELECT name FROM add_to_org) AS name

	`, params.TargetID, params.UserID, params.Role).Scan(
		&newMember.TargetID,
		&newMember.UserID,
		&newMember.Role,
		&newMember.CreatedAt,
		&newMember.Name,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.OrgTargetMember{}, domain.ErrRepoUserNotOrgMember
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503": // Ошибка когда нет ключа пользователя (НЕТ ПОЛЬЗОВАТЕЛЯ КОРОЧЕ, но вообще и на организацию триггерит)
				return model.OrgTargetMember{}, domain.ErrRepoNotFound
			case "23505": // На случай если нарушена уникальность (Пользователь уже в организации)
				return model.OrgTargetMember{}, domain.ErrRepoDuplicate
			}
		}

		return model.OrgTargetMember{}, domain.ErrRepoInternal
	}

	return newMember, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО СЕКЦИЯМ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// =================== Создание новой структуры ===================

func (r *OrganizationPanelRepo) CreateOrgSection(
	ctx context.Context,
	params *model.CreateOrgSection,
) (model.OrgSection, error) {
	newSection := model.OrgSection{}

	err := db.Pool.QueryRow(ctx, `
		INSERT INTO org_sections(structure_id, name, type)
		VALUES($1, $2, $3)
		RETURNING id, structure_id, name, type, created_at
	`, params.StructureID, params.Name, params.Type).Scan(
		&newSection.ID,
		&newSection.StructureID,
		&newSection.Name,
		&newSection.Type,
		&newSection.CreatedAt,
	)

	if err != nil {
		return model.OrgSection{}, domain.ErrRepoInternal
	}

	return newSection, nil
}

// ========== Получение всех секций структуры для фронта ==========

// ПОЛУЧАЕМ МАССИВ ИЗ ПЛОСКОГО СПИСКА (ПОФИКШЕНО)
//
//	Получаем:
//	- секцию,
//	- айди чата секции
//	- роль в организации
//	- роль в структуре
//	- роль в секции
func (r *OrganizationPanelRepo) GetOrgSections(
	ctx context.Context,
	orgID int64,
	userID int64,
	structureID int64,
) ([]model.SectionWithAllRole, error) {
	sections := []model.SectionWithAllRole{}

	rows, err := db.Pool.Query(ctx, `
		SELECT
			section.id, section.structure_id, section.name, section.type, section.created_at,
			COALESCE(org_member.role, 'none') AS org_role,
			COALESCE(structure_member.role, 'none') AS structure_role,
			COALESCE(section_member.role, 'none') AS section_role,
			section_chat.id AS section_chat_id

		FROM org_structures structure

		LEFT JOIN org_sections section
			ON section.structure_id = structure.id

		JOIN org_members org_member
			ON org_member.org_id = structure.org_id
			AND org_member.user_id = $1
		
		LEFT JOIN org_structure_members structure_member
			ON structure_member.structure_id = structure.id
			AND structure_member.user_id = $1
		
		LEFT JOIN org_section_members section_member
			ON section.id = section_member.section_id
			AND section_member.user_id = $1

		LEFT JOIN org_chat_channels section_chat
			ON section_chat.section_id = section.id
			AND section_chat.parent_id IS NULL

		WHERE structure.id = $2 AND structure.org_id = $3

	`, userID, structureID, orgID)

	if err != nil {
		return nil, domain.ErrRepoInternal
	}
	defer rows.Close()

	for rows.Next() {
		section := model.SectionWithAllRole{}

		err := rows.Scan(
			&section.ID, &section.StructureID, &section.Name, &section.Type, &section.CreatedAt,
			&section.OrgRole,
			&section.StructureRole,
			&section.SectionRole,
			&section.ChatID,
		)
		if err != nil {
			return nil, domain.ErrRepoFailedScan
		}

		sections = append(sections, section)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.ErrRepoInternal
	}

	return sections, nil
}

// =================== Операции с пользователями ===================

func (r *OrganizationPanelRepo) AddSectionMember(
	ctx context.Context,
	params *model.OrgAddMember,
) (model.OrgTargetMember, error) {
	newMember := model.OrgTargetMember{}

	err := db.Pool.QueryRow(ctx, `
		WITH parent_structure AS(
			SELECT structure_id FROM org_sections WHERE id = $1
		),

		add_to_org AS(
			INSERT INTO org_members (org_id, user_id, name, role)
			VALUES ($2, $3, 'New Member', 'member')
			ON CONFLICT (org_id, user_id) DO UPDATE SET name = org_members.name
			RETURNING name, user_id
		),

		add_to_struct AS(
			INSERT INTO org_structure_members (structure_id, user_id, role)
			SELECT ps.structure_id, ato.user_id, 'member'
			FROM parent_structure ps, add_to_org ato
			ON CONFLICT (structure_id, user_id) DO UPDATE SET role = org_structure_members.role
			RETURNING user_id
		)

		INSERT INTO org_section_members (section_id, user_id, role)
		VALUES ($1, ats.user_id, $4)
		FROM add_to_struct ats
		RETURNING section_id, user_id, role, created_at, (SELECT name FROM add_to_org) AS name

	`, params.TargetID, params.OrgID, params.UserID, params.Role).Scan(
		&newMember.TargetID,
		&newMember.UserID,
		&newMember.Role,
		&newMember.CreatedAt,
		&newMember.Name,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.OrgTargetMember{}, domain.ErrRepoUserNotOrgMember
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503": // Ошибка когда нет ключа пользователя (НЕТ ПОЛЬЗОВАТЕЛЯ КОРОЧЕ, но вообще и на организацию триггерит)
				return model.OrgTargetMember{}, domain.ErrRepoNotFound
			case "23505": // На случай если нарушена уникальность (Пользователь уже в организации)
				return model.OrgTargetMember{}, domain.ErrRepoDuplicate
			}
		}

		return model.OrgTargetMember{}, domain.ErrRepoInternal
	}

	return newMember, nil
}

////‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОД ДЛЯ ДОБАВЛЕНИЯ ЧАТА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
///   >> Он здесь так как нужна привязка будет, да и создаётся он в панели организации     /
//________________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ UPDATE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ DELETE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ФИКСИТЬ
func (r *OrganizationPanelRepo) GetOrgMembers(
	ctx context.Context,
	orgID int64,
	lastID int64,
	limit int64,
) ([]model.OrgTargetMember, error) {
	orgMembers := []model.OrgTargetMember{}

	rows, err := db.Pool.Query(ctx, `
		SELECT org_id, user_id, name, role, created_at
		FROM org_members
		WHERE org_id = $1 
			AND user_id > $2
		ORDER BY user_id ASC 
		LIMIT $3
	`, orgID, lastID, limit)
	if err != nil {
		return nil, domain.ErrRepoInternal
	}
	defer rows.Close()

	for rows.Next() {
		member := model.OrgTargetMember{}
		err := rows.Scan(&member.TargetID, &member.UserID, &member.Name, &member.Role, &member.CreatedAt)
		if err != nil {
			return nil, domain.ErrRepoFailedScan
		}

		orgMembers = append(orgMembers, member)
	}

	// Первый раз использую, если что-то с бд будет или интернетом, и список будет не полным, то сразу в ошибку
	if err = rows.Err(); err != nil {
		return nil, domain.ErrRepoInternal
	}

	return orgMembers, nil
}
