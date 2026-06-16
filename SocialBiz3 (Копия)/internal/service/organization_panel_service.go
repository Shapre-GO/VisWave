package service

import (
	"context"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
)

type OrganizationPanelService struct {
	repo *repository.OrganizationPanelRepo
}

func NewOrganizationPanelService(repo *repository.OrganizationPanelRepo) *OrganizationPanelService {
	return &OrganizationPanelService{repo: repo}
}

// -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- //
// ТУТ КОМЕНТАРИЙ ЧТО ДЕЛАТЬ НАДО ПО ДОБАЛВЛЕНИЮ
// ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD -- ADD//

////‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПОЛУЧЕНИЕ ПАНЕЛИ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
/// >> Тут получаем всё чтобы человек мог работать с панелью, вид зависит от роли юзера   /
//_______________________________________________________________________________________/

// ================ Получение готовой организации =================
//
//	>> С каналами и комнатами внутри (Без сообщений)
//
//	**** ПО ВОЗМОЖНОСТИ ДОБАВИТЬ ПОТОМ ПАРАЛЛЕЛКУ ****
func (s *OrganizationPanelService) GetOrganizationPanel(
	ctx context.Context,
	orgID int64,
	userID int64,
) (model.OrganizationPanel, error) {
	// Делаем флаг есть ли админсие права в организации
	orgAdminRule := false

	// 1 - Получаем карточку панели с инфой об организации
	orgInfo, err := s.repo.GetOrganizationInfo(ctx, userID, orgID)
	if err != nil {
		return model.OrganizationPanel{}, err
	}
	// -- Поднимаем флаг, что есть админка (если есть)
	orgAdminRule = orgInfo.ActiveRole == "owner" || orgInfo.ActiveRole == "admin"
	// -- Сразу добавляем результат в часть модели
	orgInfo.IsAdmin = orgAdminRule

	// 2 - Получаем структуры и сортируем их
	structuresSorting := model.StructuresOnType{
		PrivateStructures: make([]model.PanelStructure, 0),
		PublicStructures:  make([]model.PanelStructure, 0),
	}

	structures, err := s.repo.GetOrgStructures(ctx, userID, orgID)
	if err != nil {
		return model.OrganizationPanel{}, err
	}

	for _, row := range structures {
		// Активные правила для обработки
		isOrgAdmin := orgAdminRule
		isStructAdmin := row.StructureRole == "moderator"
		isMember := row.StructureRole == "member"
		isPublic := row.Type == "public"

		if isOrgAdmin || isStructAdmin || isMember || isPublic {

			// -- Для цикла инициализируем
			structureWithType := model.PanelStructure{
				OrgStructure: row.OrgStructure,
				IsAdmin:      isOrgAdmin || isStructAdmin,
				ChatID:       row.ChatID,
			}

			if isPublic {
				structuresSorting.PublicStructures = append(structuresSorting.PublicStructures, structureWithType)
			} else {
				structuresSorting.PrivateStructures = append(structuresSorting.PrivateStructures, structureWithType)
			}
		}
	}

	panel := model.OrganizationPanel{
		OrgInfo:    orgInfo,
		Structures: structuresSorting,
	}

	return panel, nil
}

// ================= Получение секций организации =================
//
//	>> После нажатия на структуру получаем её секции
func (s *OrganizationPanelService) GetStructureSections(
	ctx context.Context,
	structureID int64,
	userID int64,
	orgID int64,
) (model.SectionsOnType, error) {

	sections, err := s.repo.GetOrgSections(ctx, orgID, userID, structureID)
	if err != nil {
		return model.SectionsOnType{}, err
	}

	if len(sections) == 0 {
		return model.SectionsOnType{}, domain.ErrInvalidParams
	}

	isAdmin := sections[0].OrgRole == "owner" ||
		sections[0].OrgRole == "admin" ||
		sections[0].StructureRole == "moderator"

	sectionSorting := model.SectionsOnType{
		PrivateSections: make([]model.PanelSection, 0),
		LimitedSections: make([]model.PanelSection, 0),
		PublicSections:  make([]model.PanelSection, 0),
		IsAdmin:         isAdmin,
	}

	for _, row := range sections {
		// Правила обработки
		isTutor := isAdmin || row.SectionRole == "tutor"
		accessToSection := isAdmin || row.SectionRole != "none"
		emptySection := row.ID == nil

		if emptySection {
			return sectionSorting, nil
		}

		sectionWithType := model.OrgSection{
			ID:          *row.ID,
			StructureID: *row.StructureID,
			Name:        *row.Name,
			Type:        *row.Type,
			CreatedAt:   *row.CreatedAt,
		}
		panelSection := model.PanelSection{
			OrgSection: sectionWithType,
			IsAdmin:    isTutor,
			ChatID:     row.ChatID,
		}

		switch {
		case sectionWithType.Type == "private" && accessToSection,
			sectionWithType.Type == "limited" && accessToSection:
			sectionSorting.PrivateSections = append(sectionSorting.PrivateSections, panelSection)

		case sectionWithType.Type == "limited" && !accessToSection:
			sectionSorting.LimitedSections = append(sectionSorting.LimitedSections, panelSection)

		case sectionWithType.Type == "public":
			sectionSorting.PublicSections = append(sectionSorting.PublicSections, panelSection)
		}
	}

	return sectionSorting, nil
}

////‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ДОБАВЛЕНИЕ ПОЛЬЗОВАТЕЛЕЙ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
/// >> Тут по добавлению будет 1 функция только она уже определяет какой запрос нужен     /
//_______________________________________________________________________________________/

func (s *OrganizationPanelService) AddOrgMember(
	ctx context.Context,
	params *model.OrgAddMember,
	currentUser int64,
) (model.OrgTargetMember, error) {
	// Проверяем что пользователь передал валидные параметры
	// 	>> Без обращения к БД, чекаем тип, роль, ник и айдишник
	if err := validateAddUserParams(params); err != nil {
		return model.OrgTargetMember{}, err
	}

	// Делаем общее обращение к БД чтобы получить роли пользователя
	// 	>> SELECT OrgRole, StructureRole, SectionRole
	roles, err := s.repo.GetOrgTargetAccessRight(
		ctx,
		currentUser,
		params.OrgID,
		params.TargetID,
		params.TargetType,
	)
	if err != nil {
		return model.OrgTargetMember{}, err
	}

	// Определяем права пользователя
	// 	>> Проверяем может ли он вообще добавлять в таргет пользователя
	if err := checkOrgAdminAccessRights(&roles, params.TargetType); err != nil {
		return model.OrgTargetMember{}, err
	}

	// Добавляем пользователя в бд по таргету
	// 	>> Важно, что тут оно как веткой добавляется
	newUser := model.OrgTargetMember{}

	switch params.TargetType {
	case "organization":
		newUser, err = s.repo.AddOrgMember(ctx, params)
	case "structure":
		newUser, err = s.repo.AddStructureMember(ctx, params)
	case "section":
		newUser, err = s.repo.AddSectionMember(ctx, params)
	default: // Защита от огузков
		return model.OrgTargetMember{}, domain.ErrIncorrectTargetType
	}

	if err != nil {
		return model.OrgTargetMember{}, err
	}

	return newUser, nil
}

// Проверяет валидность переданных данных для добавления пользователя
func validateAddUserParams(params *model.OrgAddMember) error {
	// Создаём флаги

	// -- флаг валидности айди организации
	if params.OrgID == 0 {
		return domain.ErrInvalidOrgID
	}

	// --- флаг валидности target-a
	switch params.TargetType {
	case "organization", "structure", "section":
		// ВСЁ ОК
	default:
		return domain.ErrIncorrectTargetType
	}

	// -- флаг валидности айди таргета
	if params.TargetID == 0 {
		return domain.ErrInvalidTargetID
	}

	// --- флаг валидности Username-a
	if err := checkStrLen(params.Name, 1, 60); err != nil {
		return domain.ErrIncorrectOrgUserName
	}

	// --- флаг валидности UserID
	if params.UserID == 0 {
		return domain.ErrIncorrectOrgUserID
	}

	// --- Проверяем доступность выбранной роли
	availableRole := false

	switch params.TargetType {
	case "organization":
		availableRole = params.Role == "admin" || params.Role == "member"
	case "structure":
		availableRole = params.Role == "moderator" || params.Role == "member"
	case "section":
		availableRole = params.Role == "tutor" ||
			params.Role == "editor" ||
			params.Role == "member"
	}

	if !availableRole {
		return domain.ErrIncorrectSetRole
	}

	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОБЩИЕ ПРИВАТНЫЕ ФУНКЦИИ КОТОРЫЕ ИСПОЛЬЗУЮТСЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==== ПРОВЕРКА АДМИНСКИХ ПРАВ У ПОЛЬЗОВАТЕЛЯ ====
//
//	>> Тут можно проверить права пользователя на:
//		1 - Добавления пользователя в таргет
//		2 - Создание канала таргета
//		3 - Создание комнаты:
//			3.1 - Если паблик (всё)
//			3.2 - Если приват (орга, структура)
//				>> В секции и member может создать
//	>> Типы таргета которые обрабатываются:
//		1 - organization
//		2 - structure
//		3 - section
func checkOrgAdminAccessRights(
	roles *model.OrgUserAccessRights,
	targetType string,
) error {
	// Создаём ветку прав (орга, структура, секция)
	orgRights := roles.OrgRole == "owner" ||
		roles.OrgRole == "admin"
	structureRights := orgRights ||
		(roles.StructureRole != nil && *roles.StructureRole == "moderator")
	sectionRights := structureRights ||
		(roles.SectionRole != nil && *roles.SectionRole == "tutor")

	// В зависимости от таргета проверяем права
	if (targetType == "organization" && orgRights) ||
		(targetType == "structure" && structureRights) ||
		(targetType == "section" && sectionRights) {

		return nil
	}
	return domain.ErrNoRights
}

// ==============================================================================
// ====================== СОЗДАНИЕ СТРУКТУРЫ В ОРГАНИЗАЦИИ ======================
// ==============================================================================

func (s *OrganizationPanelService) CreateOrgStructure(
	ctx context.Context,
	userID int64,
	params *model.CreateOrgStructure,
) (model.OrgStructure, error) {
	// 1 - Делаем валидацию парамметров
	if err := validateParamsForCreateStructure(userID, params); err != nil {
		return model.OrgStructure{}, err
	}
	// 2 - Получаем активные права пользователя
	roles, err := s.repo.GetOrgTargetAccessRight(
		ctx,
		userID,
		params.OrgID, // Айди организации
		params.OrgID, // Айди Таргета (Т.к это создание структуры, то обращаемся к роли организации)
		"organization",
	)
	if err != nil {
		return model.OrgStructure{}, err
	}
	// 3 - Делаем проверку доступа
	if err := checkAccessRightForCreateTarget("structure", &roles); err != nil {
		return model.OrgStructure{}, err
	}

	// 4 - Создание структуры
	newStructure, err := s.repo.CreateOrgStructure(ctx, params)
	if err != nil {
		return model.OrgStructure{}, err
	}

	return newStructure, nil

}

func validateParamsForCreateStructure(userID int64, params *model.CreateOrgStructure) error {
	// 1 - Проверка ID пользователя
	if userID <= 0 {
		return domain.ErrNotCorrectUserID
	}
	// 2 - Проверка ID организации
	if params.OrgID <= 0 {
		return domain.ErrNotCorrectOrgID
	}
	// 3 - Проверка валидности имени
	if params.Name == "" {
		return domain.ErrNotCorrectStructureName
	}
	// 4 - Проверка валидности Типа таргета
	if params.Type != "public" && params.Type != "private" {
		return domain.ErrNotCorrectTargetType
	}

	return nil
}

// ОБЩАЯ ПРОВЕРКА ДЛЯ ПРОВЕРКИ ПРАВ СОЗДАНИЯ ТАРГЕТА (СТРУКТУРЫ \ СЕКЦИИ)
func checkAccessRightForCreateTarget(
	targetType string,
	roles *model.OrgUserAccessRights,
) error {

	orgIsAdmin := roles.OrgRole == "owner" || roles.OrgRole == "admin"
	structureIsAdmin := orgIsAdmin ||
		(roles.StructureRole != nil && *roles.StructureRole == "moderator")

	switch targetType {
	case "structure":
		if orgIsAdmin {
			return nil
		}
	case "section":
		if structureIsAdmin {
			return nil
		}
	default:
		return domain.ErrNotCorrectTargetType
	}

	return domain.ErrNotAccessRights
}

// ==============================================================================
// ======================= СОЗДАНИЕ СЕКЦИИ В ОРГАНИЗАЦИИ ========================
// ==============================================================================

func (s *OrganizationPanelService) CreateOrgSection(
	ctx context.Context,
	userID int64,
	params *model.CreateOrgSection,
) (model.OrgSection, error) {

	// 1 - Валидация входных параметров
	if err := validateParamsForCreateSection(userID, params); err != nil {
		return model.OrgSection{}, err
	}
	// 2 - Запрос ролей пользователя
	roles, err := s.repo.GetOrgTargetAccessRight(
		ctx,
		userID,
		params.OrgID,
		params.StructureID,
		"structure",
	)
	if err != nil {
		return model.OrgSection{}, err
	}
	// 3 - Проверка прав доступа пользователя
	if err := checkAccessRightForCreateTarget("section", &roles); err != nil {
		return model.OrgSection{}, err
	}
	// 4 - Создание секции структуры
	newSection, err := s.repo.CreateOrgSection(ctx, params)
	if err != nil {
		return model.OrgSection{}, err
	}

	return newSection, nil
}

func validateParamsForCreateSection(userID int64, params *model.CreateOrgSection) error {
	// 1 - Проверка ID юзера
	if userID <= 0 {
		return domain.ErrNotCorrectUserID
	}
	// 2 - Проверка ID структуры
	if params.StructureID <= 0 {
		return domain.ErrNotCorrectStructureID
	}
	// 3 - Валидация имени
	if params.Name == "" {
		return domain.ErrNotCorrectSectionName
	}
	// 4 - Проверка типа таргета
	if params.Type != "public" &&
		params.Type != "private" &&
		params.Type != "limited" {

		return domain.ErrNotCorrectTargetType
	}

	return nil
}
