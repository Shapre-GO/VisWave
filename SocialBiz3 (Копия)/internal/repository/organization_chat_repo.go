package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/jackc/pgx/v5"
)

type OrganizationChatRepo struct{}

func NewOrganizationChatRepo() *OrganizationChatRepo {
	return &OrganizationChatRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО КАНАЛАМ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ============= Создание чата определенному Таргету ==============
func (r *OrganizationChatRepo) CreateTargetChatChannel(
	ctx context.Context,
	params *model.CreateOrgTargetChatChannel,
) (model.OrgChatID, error) {

	var id model.OrgChatID

	err := db.Pool.QueryRow(ctx, `
		-- 1 - Добавляем канал + Проверяем был ли он
		WITH add_chat_channel AS(
			INSERT INTO org_chat_channels (
				org_id, parent_id,
				name, type, 
				organization_id, structure_id, section_id
			)
			SELECT 
				$1, NULL,
				$5, 'private',
				$2, $3, $4
			-- В бд индекс выставлен что null тоже значение
			ON CONFLICT (org_id, organization_id, structure_id, section_id) 
				WHERE parent_id IS NULL
				DO NOTHING
			RETURNING id
		)	
		-- 2 - Добавляем ГЛАВНУЮ комнату в этот канал!
		-- именно главная комната открывается из панели сразу
		INSERT INTO org_chat_channels(
			org_id, parent_id, is_main_room,
			name, type
		)
		SELECT 
			$1, acc.id, true,
			'Main Room', 'public'
		FROM add_chat_channel acc
		RETURNING parent_id
	`,
		params.OrgID,
		params.OrganizationID,
		params.StructureID,
		params.SectionID,
		params.Name).Scan(&id)

	if err != nil {
		fmt.Print(err)
		if errors.Is(err, pgx.ErrNoRows) {
			return id, domain.ErrRepoDuplicate
		}

		return id, domain.ErrRepoInternal
	}

	return id, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО КОМНАТАМ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ================== Создание комнаты в канале ===================
func (r *OrganizationChatRepo) CreateOrgChatRoom(
	ctx context.Context,
	params *model.CreateOrgChatRoom,
) (model.RoomsForPanel, error) {

	newRoom := model.RoomsForPanel{}

	err := db.Pool.QueryRow(ctx, `
		INSERT INTO org_chat_channels (org_id, parent_id, name, type)
		VALUES ($1, $2, $3, $4)
		RETURNING 
			id, name, is_main_room, type,
			last_message_id, created_at
	
	`, params.OrgID, params.ParentID, params.Name, params.Type).Scan(
		&newRoom.ID, &newRoom.Name, &newRoom.IsMain, &newRoom.Type,
		&newRoom.LastMessageID, &newRoom.CreatedAt,
	)

	if err != nil {
		return model.RoomsForPanel{}, domain.ErrRepoInternal
	}

	return newRoom, nil
}

// =============== Получение ролей и типа таргета =================
//
//	>> На основе переданного пользователем айди канала
func (r *OrganizationChatRepo) GetOrgRoomAccessRight(
	ctx context.Context,
	channelID int64,
	userID int64,
) (model.OrgUserAccessRightsAndTarget, error) {

	rolAndTarg := model.OrgUserAccessRightsAndTarget{}

	err := db.Pool.QueryRow(ctx, `
		-- Парсим с айди канала нужные данные
		WITH channel AS(
			SELECT 
				org_id, -- айди организации

				CASE -- Получаем тип таргета переданного канала
					WHEN organization_id IS NOT NULL  THEN 'organization'
					WHEN structure_id    IS NOT NULL  THEN 'structure'
					WHEN section_id      IS NOT NULL  THEN 'section'
				END AS target_type,

				CASE -- Получаем айди таргета к которому относиться канал	
					WHEN organization_id IS NOT NULL  THEN organization_id
					WHEN structure_id    IS NOT NULL  THEN structure_id
					WHEN section_id      IS NOT NULL  THEN section_id
				END AS target_id

				FROM org_chat_channels
				WHERE id = $1 AND parent_id IS NULL
		)
		-- Пишем всё что мы хотим забрать. Это: Тип таргета и роли
		SELECT 
			c.target_type,
			om.role AS org_role,
			ostm.role AS structure_role,
			osem.role AS section_role
		FROM channel c

		JOIN org_members om 
			ON om.org_id = c.org_id
			AND om.user_id = $2

		LEFT JOIN org_structure_members ostm
			ON ostm.user_id = om.user_id
			AND ostm.structure_id = (
				CASE -- Пишем кейсы на случай разных таргетов
					-- Если структура, то просто передаём айдишник
					WHEN c.target_type = 'structure' 
						THEN c.target_id

					-- Если секция, то идём в неё и берем родительский айдишник
					WHEN c.target_type = 'section' 
						THEN (
							SELECT structure_id 
							FROM org_sections 
							WHERE id = c.target_id
						)
					-- На случай если орга - то просто игнор
					ELSE NULL
				END
			)
		
		LEFT JOIN org_section_members osem
			ON osem.user_id = om.user_id
			AND osem.section_id = c.target_id
			AND c.target_type = 'section'
		
	`, channelID, userID).Scan(
		&rolAndTarg.TargetType,
		&rolAndTarg.OrgRole,
		&rolAndTarg.StructureRole,
		&rolAndTarg.SectionRole,
	)

	if err != nil {
		return model.OrgUserAccessRightsAndTarget{}, domain.ErrRepoInternal
	}

	return rolAndTarg, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО ПАНЕЛИ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (r *OrganizationChatRepo) GetOrgChatPanel(
	ctx context.Context,
	userID int64,
	orgID int64,
) ([]model.ChannelsWithRoomsParsing, error) {

	channelsAndRooms := []model.ChannelsWithRoomsParsing{}

	rows, err := db.Pool.Query(ctx, `
		SELECT 
		-- Собираем всё по каналу и комнатам
			channel.id, channel.name, channel.type, channel.avatar_url, channel.last_message_id, channel.created_at,
			channel.parent_id, channel.is_main_room, channel.organization_id, channel.structure_id, channel.section_id,
		-- Достаём все роли пользователя 
			org_member.role AS org_role,
			COALESCE(structure_member.role, 'none') AS structure_role,
			COALESCE(section_member.role, 'none') AS section_role,
			chat_member.user_id AS private_member,
		-- Достаём кол-во непрочитанных сообщений
			COALESCE(channel.last_message_id - chat_member.last_message_id, channel.last_message_id) AS unread_count,
			message.created_at AS last_message_time
		
		FROM org_chat_channels channel 

		JOIN org_members org_member
			ON org_member.org_id = channel.org_id
			AND org_member.user_id = $1
		
		LEFT JOIN org_sections active_section
			ON active_section.id = channel.section_id

		-- Связываем чтобы достать роль в структуре.
		-- Важный момент что если мы в секции сейчас то ищем какой структуре она принадлежит и берем роль структурную
		LEFT JOIN org_structure_members structure_member
			ON structure_member.structure_id = COALESCE(channel.structure_id, active_section.structure_id)
			AND structure_member.user_id = $1
			
		LEFT JOIN org_section_members section_member
			ON section_member.section_id = channel.section_id
			AND section_member.user_id = $1
		
		LEFT JOIN org_chat_members chat_member
			ON chat_member.chat_id = channel.id
			AND chat_member.user_id = $1

		LEFT JOIN org_messages message
			ON channel.last_message_id = message.id
			
		WHERE channel.org_id = $2
		ORDER BY COALESCE(message.created_at, channel.created_at) DESC

	`, userID, orgID)

	if err != nil {
		return []model.ChannelsWithRoomsParsing{}, domain.ErrRepoInternal
	}

	defer rows.Close()

	for rows.Next() {
		cAndR := model.ChannelsWithRoomsParsing{}

		err := rows.Scan(
			&cAndR.ID, &cAndR.Name, &cAndR.Type, &cAndR.AvatarUrl, &cAndR.LastMessageID, &cAndR.CreatedAt,
			&cAndR.ParentID, &cAndR.IsMainRoom, &cAndR.OrganizationID, &cAndR.StructureID, &cAndR.SectionID,
			&cAndR.OrganizationRole,
			&cAndR.StructureRole,
			&cAndR.SectionRole,
			&cAndR.PrivateMemberID,
			&cAndR.UnreadMessageCount,
			&cAndR.LastMessageTime,
		)
		if err != nil {
			fmt.Print(err)
			return []model.ChannelsWithRoomsParsing{}, domain.ErrRepoFailedScan
		}

		channelsAndRooms = append(channelsAndRooms, cAndR)
	}

	return channelsAndRooms, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПО ЧАТУ ОРГАНИЗАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ================ Создание сообщение в комнате ==================
//
//	>> Простое создание нового сообщения в канале
func (r *OrganizationChatRepo) CreateOrgMessage(
	ctx context.Context,
	params *model.CreateOrgMessage,
) (model.OrgMessage, error) {

	newMessage := model.OrgMessage{}

	err := db.Pool.QueryRow(ctx, `
		INSERT INTO org_messages (channel_id, user_id, text_content)
		VALUES ($1, $2, $3)
		RETURNING channel_id, id, user_id, text_content, created_at

	`, params.RoomID, params.UserID, params.TextContent).Scan(
		&newMessage.RoomID, &newMessage.ID, &newMessage.UserID,
		&newMessage.TextContent, &newMessage.CreatedAt,
	)
	if err != nil {
		
		return model.OrgMessage{}, domain.ErrRepoInternal
	}

	return newMessage, nil
}

// ================================================================
// ======= Проверка прав пользователя для создания сообщения ======
//
//	>> Проверяем права пользователя на основе переданной комнаты
func (r *OrganizationChatRepo) GetOrgAccessRightsForCreateMessage(
	ctx context.Context,
	userID int64,
	roomID int64,
) (model.OrgAccessRightsForCreateMessage, error) {

	rights := model.OrgAccessRightsForCreateMessage{}

	err := db.Pool.QueryRow(ctx, `
		WITH parent_channel AS(
			SELECT 
				-- Достаём мелочёвку
				room.id AS room_id,
				room.parent_id,
				room.org_id, 
				room.type,
				
				CASE -- Достаём тип таргета которой принадлежит комната
					WHEN channel.organization_id IS NOT NULL THEN 'organization'
					WHEN channel.structure_id    IS NOT NULL THEN 'structure'
					WHEN channel.section_id      IS NOT NULL THEN 'section'
				END AS target_type,

				CASE -- Достаём айди ТАРГЕТА которой принадлежит комната 
					WHEN channel.organization_id IS NOT NULL THEN channel.organization_id
					WHEN channel.structure_id    IS NOT NULL THEN channel.structure_id
					WHEN channel.section_id      IS NOT NULL THEN channel.section_id
				END AS target_id

			FROM org_chat_channels room

			JOIN org_chat_channels channel 
				ON channel.id = room.parent_id
				AND channel.parent_id IS NULL

			WHERE room.id = $1 AND room.parent_id IS NOT NULL
		)

		SELECT 
			pc.type, pc.target_type,
			om.role AS org_role,
			ostm.role AS structure_role,
			osem.role AS section_role,
			CASE -- смотрим человек участник приватки или нет
				WHEN  ocm.chat_id  IS NULL     THEN 'none'
				WHEN  ocm.chat_id  IS NOT NULL THEN 'member'
			END AS is_private_member

		FROM parent_channel pc

		JOIN org_members om -- Берем роль в организации
			ON om.org_id = pc.org_id
			AND om.user_id = $2
		
		LEFT JOIN org_structure_members ostm -- Берем роль в структуре
			ON ostm.user_id = om.user_id
			AND ostm.structure_id = (
				CASE 
					-- На случай если тип и так структура (как и айди)
					WHEN pc.target_type = 'structure' THEN pc.target_id
					-- Если у нас айди секции, то ищем айди её родителя
					WHEN pc.target_type = 'section' THEN (
						SELECT structure_id
						FROM org_sections
						WHERE id = pc.target_id
					)
				END 
			)

		LEFT JOIN org_section_members osem -- Берем роль в секции
			ON  osem.user_id    = om.user_id
			AND pc.target_type  = 'section'
			AND osem.section_id = pc.target_id
		
		LEFT JOIN org_chat_members ocm
			ON  ocm.chat_id = pc.room_id
			AND pc.type     = 'private'
			AND ocm.user_id = $2
			
	`, roomID, userID).Scan(
		&rights.RoomType, &rights.TargetType,
		&rights.OrgRole,
		&rights.StructureRole,
		&rights.SectionRole,
		&rights.IsChatMember,
	)

	if err != nil {
		fmt.Print(err)
		return model.OrgAccessRightsForCreateMessage{}, domain.ErrRepoInternal
	}

	return rights, nil
}

// Проверка прав на создание сообщений
// -- Проверить админские права организации, структуре, секции
// -- Достать тип комнаты к которой обращаемся .. Достать состоим или нет

// Получение последний 50ти сообщений в комнате
func (r *OrganizationChatRepo) GetOrgRoomMessageByID(
	ctx context.Context,
	roomID int64,
	lastMessageID *int64,
) (model.GetOrgRoomMessages, error) {

	batch := &pgx.Batch{}

	// Получение последних 50 сообщений
	batch.Queue(`
		SELECT 
			omes.id,
			omes.channel_id, 
			omes.user_id, 
			omes.text_content, 
			omes.created_at,
			up.avatar_url,
			omemb.name
		FROM org_messages omes
		-- Берем аватарку пользователя
		JOIN users_profile up 
			ON up.user_id = omes.user_id
		-- Берем имя пользователя
		LEFT JOIN org_members omemb
			ON omemb.user_id = omes.user_id
		
		WHERE omes.channel_id = $1 
			-- Если айди ласт Нулл, то просто отдаём 50 новых 
			-- Важно! Что в слайсе новые сообщения в начале, а не в конце
			AND ($2 = 0 OR omes.id < $2)
		ORDER BY omes.channel_id DESC, omes.id DESC
		LIMIT 50
	`, roomID, lastMessageID)

	// Получение всех ссылок которые находяться в последних 50ти файлах
	batch.Queue(`
		SELECT id, message_id, file_name, file_path, file_size, file_type, created_at
		FROM org_message_files
		WHERE message_id IN(
			SELECT id 
			FROM org_messages
			WHERE channel_id = $1
				AND ($2 = 0 OR id < $2)
			ORDER BY channel_id DESC, id DESC
			LIMIT 50
		)
	`, roomID, lastMessageID)

	// Отправляем запросы одним обращением
	br := db.Pool.SendBatch(ctx, batch)
	// Закрываем поток
	defer br.Close()

	// Читаем все найденные сообщения
	rows_message, err := br.Query()
	if err != nil {
		return model.GetOrgRoomMessages{}, domain.ErrRepoInternal
	}
	// Объявляем куда будем кидать сообщения
	messages := model.GetOrgRoomMessages{
		Messages: []model.OrgMessage{},
		RoomID:   roomID,
	}

	for rows_message.Next() {
		message := model.OrgMessage{}

		err := rows_message.Scan(
			&message.ID,
			&message.RoomID,
			&message.UserID,
			&message.TextContent,
			&message.CreatedAt,
			&message.UserAvatar,
			&message.UserName,
		)

		if err != nil {
			rows_message.Close()
			return model.GetOrgRoomMessages{}, domain.ErrRepoInternal
		}
		// -- сразу создаю пустой слайс файлов внутри сообщения (НЕ NULL)
		message.Files = []model.OrgMessageFile{}
		messages.Messages = append(messages.Messages, message)
	}
	if err = rows_message.Err(); err != nil {
		rows_message.Close()
		return model.GetOrgRoomMessages{}, domain.ErrRepoFailedScan
	}
	rows_message.Close()

	// Читаем все файлы которые нашли в последних сообщениях
	rows_file, err := br.Query()
	if err != nil {
		return model.GetOrgRoomMessages{}, nil
	}
	defer rows_file.Close()

	// Карта для склейки
	filesMap := make(map[int64][]model.OrgMessageFile)

	for rows_file.Next() {
		file := model.OrgMessageFile{}

		err := rows_file.Scan(
			&file.ID,
			&file.MessageID,
			&file.FileName,
			&file.FilePath,
			&file.FileSize,
			&file.FileType,
			&file.CreatedAt,
		)

		if err != nil {
			return model.GetOrgRoomMessages{}, domain.ErrRepoFailedScan
		}

		filesMap[file.MessageID] = append(filesMap[file.MessageID], file)
	}
	if err = rows_file.Err(); err != nil {
		return model.GetOrgRoomMessages{}, domain.ErrRepoInternal
	}

	for i := 0; i < len(messages.Messages); i++ {
		msgID := messages.Messages[i].ID
		if msgFile, exists := filesMap[msgID]; exists {
			messages.Messages[i].Files = msgFile
		}
	}

	slices.Reverse(messages.Messages)

	return messages, nil
}
