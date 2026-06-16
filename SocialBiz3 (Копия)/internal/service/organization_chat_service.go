package service

import (
	"context"
	"fmt"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
)

type OrganizationChat struct {
	repo_chat  *repository.OrganizationChatRepo
	repo_panel *repository.OrganizationPanelRepo
}

func NewOrganizationChatService(
	repo_chat *repository.OrganizationChatRepo,
	repo_panel *repository.OrganizationPanelRepo,
) *OrganizationChat {
	return &OrganizationChat{
		repo_chat:  repo_chat,
		repo_panel: repo_panel,
	}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СОЗДАНИЕ ГЛАВНОГО КАНАЛА ТАРГЕТУ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (s *OrganizationChat) CreateOrgTargetChannel(
	ctx context.Context,
	params *model.CreateOrgTargetChatChannel,
) (model.OrgChatID, error) {

	var id model.OrgChatID

	// 1 - Проверяем что пришли валидные данные
	if err := validateCreateChatParams(params); err != nil {
		return id, err
	}
	// 2 - Достаём роли по таргетам в БД (роли в: организации, структуре, секции)
	roles, err := s.repo_panel.GetOrgTargetAccessRight(
		ctx,
		params.CurrentUserID,
		params.OrgID,
		params.TargetID,
		params.TargetType,
	)
	if err != nil {
		return id, err
	}
	// 3 - Проверяем доступ к созданию канала таргета
	if err := checkOrgAdminAccessRights(&roles, params.TargetType); err != nil {
		return id, err
	}
	// 4 - Создание канала таргета
	id, err = s.repo_chat.CreateTargetChatChannel(ctx, params)
	if err != nil {
		return id, err
	}

	return id, nil
}

// Проверяем валидность для создания чата
func validateCreateChatParams(params *model.CreateOrgTargetChatChannel) error {
	// 1 - Валидация айди организации
	if params.OrgID == 0 {
		return domain.ErrInvalidOrgID
	}
	// 2 - Валидация айди таргета
	if params.TargetID == 0 {
		return domain.ErrInvalidTargetID
	}
	// 3 - Валидация типа таргета
	// 	>> Сохраняем ячейку памяти с айди таргета (Для сохрана)
	// Защищаем её от изменений из вне, но как я понял если какой-то
	// огузок обратиться напрямую к указателю - это не спасёт, но вопрос "ЗАЧЕМ?"
	activeTargetID := params.TargetID

	switch params.TargetType {
	case "organization":
		params.OrganizationID = &activeTargetID
	case "structure":
		params.StructureID = &activeTargetID
	case "section":
		params.SectionID = &activeTargetID
	default:
		return domain.ErrIncorrectTargetType
	}

	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СОЗДАНИЕ КОМНАТ КАНАЛА ТАРГЕТУ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (s *OrganizationChat) CreateOrgTargetRoom(
	ctx context.Context,
	params *model.CreateOrgChatRoom,
) (model.RoomsForPanel, error) {

	var newRoom model.RoomsForPanel

	// 1 - Делаем валидацию данных
	if err := validateAddOrgRoomParams(params); err != nil {
		return model.RoomsForPanel{}, err
	}

	// 2 - Получаем роли пользователя и тип таргета канала
	rolesAndTarget, err := s.repo_chat.GetOrgRoomAccessRight(
		ctx,
		params.ParentID,
		params.CurrentUserID,
	)
	if err != nil {
		return model.RoomsForPanel{}, err
	}

	// 3 - Проверяем право создание комнаты
	// 	>> в зависимости от типа комнаты обращаемся к разным методам

	// --- Разделяю данные для старого метода
	onlyRoles := rolesAndTarget.OrgUserAccessRights
	onlyTargetType := rolesAndTarget.TargetType

	switch params.Type {
	case "public":
		// --- Проверяем права на создание на основе ролей
		if err := checkOrgAdminAccessRights(&onlyRoles, onlyTargetType); err != nil {
			return model.RoomsForPanel{}, err
		}

	case "private":
		if err := checkAccessRightForCreatePrivateRoom(
			&onlyRoles,
			onlyTargetType,
		); err != nil {
			return model.RoomsForPanel{}, err
		}
	default:
		return model.RoomsForPanel{}, domain.ErrIncorrectTargetType
	}

	// 4 - Запрос в бд на создание комнаты
	newRoom, err = s.repo_chat.CreateOrgChatRoom(ctx, params)
	if err != nil {
		return model.RoomsForPanel{}, err
	}

	return newRoom, nil
}

// ===== Приватка - валидация параметров для создания комнаты =====
func validateAddOrgRoomParams(params *model.CreateOrgChatRoom) error {
	// 1 - Проверяем айди организации
	if params.OrgID == 0 {
		return domain.ErrInvalidOrgID
	}
	// 2 - Проверка наличия айдишника канала
	if params.ParentID == 0 {
		return domain.ErrInvalidChannelID
	}
	// 3 - Проверка имени комнаты
	if err := checkStrLen(params.Name, 1, 60); err != nil {
		return err
	}
	// 4 - Проверка выбранного типа комнаты
	switch params.Type {
	case
		"public",
		"private":
	default:
		return domain.ErrIncorrectTargetType
	}

	return nil
}

// ==== ПРОВЕРКА АДМИНСКИХ ПРАВ У ПОЛЬЗОВАТЕЛЯ ====
//
//	>> Тут проверяем возможно создания приватной комнаты
func checkAccessRightForCreatePrivateRoom(
	onlyRoles *model.OrgUserAccessRights,
	target string,
) error {

	// -- Если есть админка хоть где-то то флаг поднят
	// 	>> Использовать только в секции!
	adminRulesSomewhere := (onlyRoles.OrgRole == "owner" || onlyRoles.OrgRole == "admin") ||
		(onlyRoles.StructureRole != nil && *onlyRoles.StructureRole == "moderator") ||
		(onlyRoles.SectionRole != nil && (*onlyRoles.SectionRole == "tutor" || *onlyRoles.SectionRole == "editor"))

	// По Таргету смотрим есть ли права на создание
	switch target {
	case
		"organization",
		"structure":

		// -- Обращаемся к функции чтобы проверить
		if err := checkOrgAdminAccessRights(onlyRoles, target); err != nil {
			return err
		}

	case "section":
		sectionAccessRights := adminRulesSomewhere ||
			(onlyRoles.SectionRole != nil && *onlyRoles.SectionRole == "member")

		if sectionAccessRights {
			return nil
		}
		return domain.ErrNoRights

	default:
		return domain.ErrIncorrectTargetType
	}

	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПОЛУЧЕНИЕ ЧАТ ПАНЕЛИ В ЦЕЛОМ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ================= Получение готовой чат панели =================
//
//	>> С каналами и комнатами внутри (Без сообщений)
func (s *OrganizationChat) ChatPanel(
	ctx context.Context,
	userID int64,
	orgID int64,
) ([]model.OrgChatPanel, error) {
	chat, err := s.repo_chat.GetOrgChatPanel(ctx, userID, orgID)
	if err != nil {
		return nil, err
	}
	if len(chat) == 0 {
		return []model.OrgChatPanel{}, nil
	}

	// Получаем слайсы с каналами к которым есть доступ и ВООБЩЕ ВСЕ КОМНАТЫ!
	availableChannels, availableRooms := getAvailableChannelsAndRooms(chat)

	// Формируем финальный список и выделяем под него память
	finalPanel := make([]model.OrgChatPanel, 0, len(availableChannels))

	// Содаём мапу для поиска по памяти
	channelsMap := make(map[int64]*model.OrgChatPanel)

	// Пробегаем по всем каналам, добавляем их в итоговый список, делаем индексацию на ячейку памяти
	for _, channel := range availableChannels {
		panel := model.OrgChatPanel{
			Channel: channel,
			Rooms:   make([]model.RoomsForPanel, 0),
		}
		// Добавляем канал в финальный массив
		finalPanel = append(finalPanel, panel)

		// Сохраняем адрес памяти созданного канала в памяти
		channelsMap[panel.Channel.ID] = &finalPanel[len(finalPanel)-1]
	}

	// Пробегаемся по всем комнатам добавляем их в доступный канал
	for _, room := range availableRooms {
		if parentChannel, exists := channelsMap[room.ParentID]; exists {
			parentChannel.Rooms = append(parentChannel.Rooms, room)
		}
	}

	return finalPanel, err
}

// =========== Приватка для получения доступных каналов ===========
//
//	>> Проверяет есть ли доступ к каналу у текущего пользователя
func checkAvailableChannel(row model.ChannelsWithRoomsParsing) bool {
	orgAdmin := row.OrganizationRole == "owner" || row.OrganizationRole == "admin"
	strModer := row.StructureRole != nil && *row.StructureRole == "moderator"
	strMember := row.StructureRole != nil
	secMember := row.SectionRole != nil

	var available bool = false

	if row.OrganizationID != nil {
		available = row.OrganizationRole == "member" || orgAdmin
	}
	if row.StructureID != nil {
		available = orgAdmin || strModer || strMember
	}
	if row.SectionID != nil {
		available = orgAdmin || strModer || secMember
	}

	return available
}

// =========== Приватка для сортировки комнат к каналам ===========
//
//	>> Заносим комнаты в каналы и отсекаем лишнее
func getAvailableChannelsAndRooms(
	rows []model.ChannelsWithRoomsParsing,
) ([]model.ChannelsForPanel, []model.RoomsForPanel) {
	// Для наполнения доступных каналов
	availableChannels := []model.ChannelsForPanel{}

	// Для наполнения доступных комнат
	availableRooms := []model.RoomsForPanel{}
	// Сортируем просто на каналы и комнаты и оставляем только доступные пользователю
	for _, row := range rows {
		// В случае каналов
		if row.ParentID == nil {

			// Проверка доступа пользователя к каналу
			if !checkAvailableChannel(row) {
				continue
			}

			// Парсим в модель
			channel := model.ChannelsForPanel{
				ID:                 row.ID,
				Name:               row.Name,
				AvatarUrl:          row.AvatarUrl,
				UnreadMessageCount: row.UnreadMessageCount,
				LastMessageID:      row.LastMessageID,
				LastMessageTime:    row.LastMessageTime,
				CreatedAt:          row.CreatedAt,
			}

			// Добаляем найденный канал в слайс
			availableChannels = append(availableChannels, channel)

		} else {
			// Проверяем доступность
			availableFlag := (row.Type == "private" && row.PrivateMemberID != nil) || row.Type == "public"

			if !availableFlag {
				continue
			}

			// Парсим в модель
			room := model.RoomsForPanel{
				ID:                 row.ID,
				Name:               row.Name,
				ParentID:           *row.ParentID,
				IsMain:             row.IsMainRoom,
				Type:               row.Type,
				UnreadMessageCount: row.UnreadMessageCount,
				LastMessageID:      row.LastMessageID,
				LastMessageTime:    row.LastMessageTime,
				CreatedAt:          row.CreatedAt,
			}

			// Добаляем найденную комнату в слайс
			availableRooms = append(availableRooms, room)
		}

	}
	return availableChannels, availableRooms
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СООБЩЕНИЯ КОМНАТЫ ОПЕРАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ================================================================
// ================= Получение сообщений комнаты ==================
//
//	>> Получаем в таком же порядке как в ТГ или ВК
func (s *OrganizationChat) GetRoomMessages(
	ctx context.Context,
	userID int64,
	roomID int64,
	lastMessageID *int64,
) (model.GetOrgRoomMessages, error) {
	fmt.Print(userID)
	// 1 - Валидация переданных данных
	// ----- проверка что айдишник юзера верный
	if userID == 0 {
		return model.GetOrgRoomMessages{}, domain.ErrInvalidUserID
	}
	// ----- проверка что айдишник комнаты верный
	if roomID == 0 {
		return model.GetOrgRoomMessages{}, domain.ErrInvalidParams
	}

	// 2 - Проверка прав доступа
	// ----- получаем всё необходимое из бд
	rightsInfo, err := s.repo_chat.GetOrgAccessRightsForCreateMessage(
		ctx,
		userID,
		roomID,
	)
	if err != nil {
		return model.GetOrgRoomMessages{}, err
	}
	// ----- обращаемся к приватке для проверки доступа
	if !checkAccessRightsForGetRoomMessages(&rightsInfo) {
		return model.GetOrgRoomMessages{}, domain.ErrNoRights
	}

	// 3 - Получаем 50 сообщений по комнате
	// ----- обращаемся к бд для получения
	messages, err := s.repo_chat.GetOrgRoomMessageByID(
		ctx,
		roomID,
		lastMessageID,
	)
	if err != nil {
		return model.GetOrgRoomMessages{}, err
	}
	// ----- переворачиваем слайс чтобы у нас новые были внизу
	//slices.Reverse(messages.Messages)

	return messages, nil
}

// ======= Приватка для проверки доступа чтения сообщений. ========
//
//	>> Возвращает TRUE в случае наличия доступа у юзера
func checkAccessRightsForGetRoomMessages(
	params *model.OrgAccessRightsForCreateMessage,
) bool {

	// 1 - Сразу проверяем приватная комната или нет, ибо там 1 условие
	if params.RoomType == "private" {
		// --- Если состоит в чате ТО ОК
		if params.IsChatMember == "member" {
			return true
		}
		return false // --- Если что-то с ролью или её нет
	}

	// 2 - Ставим список флагов для удобства
	orgAdmin := params.OrgRole == "admin" || params.OrgRole == "owner"
	orgMember := params.OrgRole == "member"

	structureAdmin := orgAdmin ||
		(params.StructureRole != nil && *params.StructureRole == "moderator")
	structureMember := params.StructureRole != nil

	sectionMember := params.SectionRole != nil

	// 3 - Проверяем доступ
	switch params.TargetType {
	case "organization":
		if orgAdmin || orgMember {
			return true
		}
	case "structure":
		if structureAdmin || structureMember {
			return true
		}
	case "section":
		if structureAdmin || sectionMember {
			return true
		}
	}

	return false
}

// ================================================================
// ================= ............................ =================
//
//	>> ........................
func (s *OrganizationChat) CreateMessage(
	ctx context.Context,
	params *model.CreateOrgMessage,
) (model.OrgMessage, error) {

	// 1 - Валидация данных сообщения
	if err := validateMessage(params); err != nil {
		return model.OrgMessage{}, err
	}
	fmt.Println("====1====")
	// 2 - Проверка прав доступа
	rightsInfo, err := s.repo_chat.GetOrgAccessRightsForCreateMessage(
		ctx,
		params.UserID,
		params.RoomID,
	)
	fmt.Println("====2====")
	if err != nil {
		return model.OrgMessage{}, err
	}
	fmt.Println("====3====")
	if err := checkAccessRightsForCreateMessage(&rightsInfo); err != nil {
		return model.OrgMessage{}, err
	}

	// 3 - Создание сообщения
	newMessage, err := s.repo_chat.CreateOrgMessage(ctx, params)
	fmt.Println("====4====")
	if err != nil {
		return model.OrgMessage{}, err
	}

	return newMessage, nil
}

// ================================================================
// ================= Валидация  =================
//
//	>> ........................
func validateMessage(message *model.CreateOrgMessage) error {
	// 1 - Проверка айди комнаты
	if message.RoomID == 0 {
		return domain.ErrInvalidRoomID
	}
	// 2 - Проверка айди пользователя
	if message.UserID == 0 {
		return domain.ErrInvalidUserID
	}
	// 3 - Проверка длины сообщения
	if err := checkStrLen(*message.TextContent, 1, 1000); err != nil {
		return err
	}

	// 4 - Тут будет проверка на файлы ПОТОМ
	return nil
}

// ================================================================
// ================= ............................ =================
//
//	>> ........................
func checkAccessRightsForCreateMessage(params *model.OrgAccessRightsForCreateMessage) error {

	// 1 - Проверка если комната приватная
	if params.RoomType == "private" {
		if params.IsChatMember == "member" {
			return nil
		}
		return domain.ErrNoRights
	}
	// 2 - Флаги для проверки
	OrgIsAdmin := params.OrgRole == "owner" || params.OrgRole == "admin"
	StrIsAdmin := OrgIsAdmin || (params.StructureRole != nil && *params.StructureRole == "moderator")
	SecIsMember := params.SectionRole != nil

	fmt.Println(OrgIsAdmin, StrIsAdmin, SecIsMember)
	// 3 - Проверки доступа в зависимости от типа таргета
	switch params.TargetType {
	case "organization":
		if OrgIsAdmin {
			return nil
		}
	case "structure":
		if StrIsAdmin {
			return nil
		}
	case "section":
		if StrIsAdmin || SecIsMember {
			return nil
		}
	}

	return domain.ErrNoRights
}

// ================================================================
// ================= ............................ =================
//
//	>> ........................
