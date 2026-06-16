package repo

import (
	"context"
	"errors"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
)

type CommunicationChannelRepo struct{}

func NewCommunicationChannelRepo() *CommunicationChannelRepo {
	return &CommunicationChannelRepo{}
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********
func (r *CommunicationChannelRepo) CreateChannel(
	ctx context.Context,
	userID int64,
	channelTargetType string, // Пользовательский канал или организации
	roomTypeCommunication string, // Зависит от @channelTargetType (ТК создание)
	params *model.CreateChannel,
) (model.GetChannel, error) {

	var respond model.GetChannel
	// --- сразу задаём дефолтные (т.к создание)
	channel := model.GetChannelBody{
		SomeUnread: false,
		AvatarURL:  nil,
	}
	room := model.GetRoom{
		RoomMessages: make([]model.GetMessage, 0),
		SomeUnread:   false,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH create_chat_channel AS(
			INSERT INTO chats (creator_id)
			VALUES ($1)
			RETURNING id AS channel_chat
		),
		create_channel AS(
			INSERT INTO chat_channels_meta (chat_id, title, description, type_access)
			SELECT ccc.channel_chat, $2, $3, $4
			FROM create_chat_channel ccc
			RETURNING 
				chat_id AS channel_chat,
				title, description, type_access 
		),
		create_chat_room AS(
			INSERT INTO chats (creator_id)
			VALUES ($1)
			RETURNING 
				id AS room_chat,
				creator_id, created_at
		),
		cross_chats AS(
			SELECT 
				cc.channel_chat  AS channel_chat,
				ccr.room_chat    AS room_chat

			FROM create_channel cc
			CROSS JOIN create_chat_room ccr
		),
		create_room AS(
			INSERT INTO chat_channels_rooms 
				(is_main, channel_id, chat_id, title, type_access, type_communication)
			SELECT 
				TRUE, cc.channel_chat, cc.room_chat, 'Main Room', 'public', $5
			FROM cross_chats cc
			RETURNING 
				is_main, channel_id, chat_id, title, 
				type_access, type_communication
		),
		user_kit_channel AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id, member_role)
			SELECT cc.channel_chat, $6, $1, 'owner'
			FROM create_channel cc
			RETURNING 1
		),
		user_kit_room AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id)
			SELECT cr.chat_id, 'room', $1
			FROM create_room cr
			RETURNING 1			
		)
		SELECT 
			channel.channel_chat, channel.title, channel.description, channel.type_access,
			room.is_main, room.channel_id, room.chat_id, room.title, 
			room.type_access, room.type_communication, 
			chat_room.creator_id, chat_room.created_at
		FROM create_channel channel
		CROSS JOIN create_room room
		CROSS JOIN create_chat_room chat_room

	`,
		userID, params.Title, params.Description, params.TypeAccess,
		roomTypeCommunication, channelTargetType).Scan(
		&channel.ChatID, &channel.Title, &channel.Description, &channel.TypeAccess,
		&room.IsMain, &room.ChannelID, &room.ChatID, &room.Title,
		&room.TypeAccess, &room.TypeCommunication, &room.CreatorID, &room.CreatedAt,
	)

	if err != nil {
		return respond, domain.ErrInternalServerError
	}

	respond.GetChannelBody = channel
	respond.Rooms = append(respond.Rooms, room)

	return respond, nil
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********
// Сначала нужна проверка прав пользователя на выполнение этих событий
func (r *CommunicationChannelRepo) UpdateChannelTextFields(
	ctx context.Context,
	userID int64,
	channelFields *model.UpdateChannelTextFields,
) (model.GetChannelBody, error) {

	channel := model.GetChannelBody{}

	err := db.Pool.QueryRow(ctx, `
		WITH channel_updating AS(
			UPDATE chat_channels_meta ccm
			SET 
				title = COALESCE($1, ccm.title),
				description = COALESCE($2, ccm.description),
				type_access = COALESCE($3, ccm.type_access)

			WHERE chat_id = $4
			RETURNING 
				chat_id, title, avatar_file_id, 
				description, type_access
		)
		SELECT 
			cu.chat_id, cu.title, pf.url, 
			cu.description, cu.type_access,
			(kit.last_read_id < chats.last_message_id) AS some_unread
		FROM channel_updating cu
		LEFT JOIN public_files pf ON pf.id = cu.avatar_file_id
		JOIN chat_participants kit ON kit.member_id = $5 AND kit.chat_id = $4
		JOIN chats ON chats.id = $4
	`,
		channelFields.Title, channelFields.Description,
		channelFields.TypeAccess, channelFields.ChatID, userID).Scan(
		&channel.ChatID, &channel.Title, &channel.AvatarURL,
		&channel.Description, &channel.TypeAccess, &channel.SomeUnread,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotFound
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********
func (r *CommunicationChannelRepo) UpdateChannelAvatar(
	ctx context.Context,
	userID int64,
	chatID int64,
	channelAvatar *model.UpdateChannelAvatar,
) (model.GetChannelBody, error) {

	channel := model.GetChannelBody{}

	err := db.Pool.QueryRow(ctx, `
		WITH file_up AS(
			INSERT INTO public_files (title, url, size, extension, author_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING 
				id AS avatar_id,
				url AS avatar_url,
				author_id 
		),
		channel_up AS(
			UPDATE chat_channels_meta ccm
			SET avatar_file_id = fu.avatar_id
			FROM file_up fu
			WHERE ccm.chat_id = $6
			RETURNING
				ccm.chat_id, ccm.title, ccm.avatar_file_id, 
				ccm.description, ccm.type_access
		)
		SELECT 
			channel.chat_id, channel.title, 
			channel.description, channel.type_access,
			file_up.avatar_url, 
			(kit.last_read_id < chats.last_message_id) AS some_unread

		FROM channel_up channel
		CROSS JOIN file_up 
		JOIN chat_participants kit ON kit.member_id = $5 AND kit.chat_id = $6
		JOIN chats ON chats.id = $6
	`,
		channelAvatar.Title, channelAvatar.URL, channelAvatar.Size,
		channelAvatar.Extension, userID, chatID).Scan(
		&channel.ChatID, &channel.Title, &channel.Description,
		&channel.TypeAccess, &channel.AvatarURL, &channel.SomeUnread,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotFound
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********
func (r *CommunicationChannelRepo) DeleteChannel(
	ctx context.Context,
	chatID int64,
) error {
	result, err := db.Pool.Exec(ctx, `--sql
		DELETE FROM chats
		WHERE chats.id = $1
	`, chatID)

	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********
// -- ТУТ ЕСТЬ ЗАЩИТА (WHEN type_communication == nil THEN 'rights')
func (r *CommunicationChannelRepo) CreateRoom(
	ctx context.Context,
	userID int64,
	params *model.CreateChannelRoom,
) (model.GetRoom, error) {

	room := model.GetRoom{
		IsMain:       false,
		SomeUnread:   false,
		RoomMessages: make([]model.GetMessage, 0),
	}

	err := db.Pool.QueryRow(ctx, `
		WITH create_chat AS(
			INSERT INTO chats (creator_id)
			VALUES ($1)
			RETURNING id, creator_id, created_at
		),
		create_room AS(
			INSERT INTO chat_channels_rooms
				(channel_id, chat_id, title, type_access, type_communication)
			SELECT $2, cc.id, $3, $4, COALESCE($5, 'rights')
			FROM create_chat cc
			RETURNING channel_id, chat_id, title, type_access, type_communication
		),
		room_kit_user AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id)
			SELECT cr.chat_id, 'room', $1
			FROM create_room cr
			RETURNING 1
		)
		SELECT 
			room.channel_id, room.chat_id, room.title, room.type_access,
            room.type_communication, chat.creator_id, chat.created_at
        FROM create_room room
		CROSS JOIN create_chat chat
	`,
		userID, params.ChannelID, params.Title,
		params.TypeAccess, params.TypeCommunication).Scan(
		&room.ChannelID, &room.ChatID, &room.Title, &room.TypeAccess,
		&room.TypeCommunication, &room.CreatorID, &room.CreatedAt,
	)
	if err != nil {
		return room, domain.ErrInternalServerError
	}
	return room, nil
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********
func (r *CommunicationChannelRepo) UpdateRoomFields(
	ctx context.Context,
	fields *model.UpdateRoomFields,
) (model.UpdateRoomFields, error) {

	room := model.UpdateRoomFields{}

	err := db.Pool.QueryRow(ctx, `
		UPDATE FROM chat_channels_rooms room
		SET 
			title = COALESCE($1 ,room.title),
			type_access = COALESCE($2 ,room.type_access),
			type_communication = COALESCE($3 ,room.type_communication),

		WHERE chat_id = $4

		RETURNING 
			chat_id, title, type_access, type_communication
	`,
		fields.Title, fields.TypeAccess, fields.TypeCommunication, fields.ChatID).Scan(
		&room.ChatID, &room.Title, &room.TypeAccess, &room.TypeCommunication,
	)
	if err != nil {
		return room, domain.ErrInternalServerError
	}
	return room, nil
}
func (r *CommunicationChannelRepo) DeleteRoom(
	ctx context.Context,
	roomID int64,
) error {
	result, err := db.Pool.Exec(ctx, `
		WITH find_chat AS(
			SELECT chat_id FROM chat_channels_rooms
			WHERE id = $1
		)
		DELETE FROM chats
		USING find_chat fc
		WHERE chats.id = fc.chat_id
	`, roomID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// *******ПЕРЕДЕЛАНО ПОД НОВОЕ*********

// ====== КОНТРОЛЬ ПОЛЬЗОВАТЕЛЕЙ ======
func (r *CommunicationChannelRepo) UserChannelAddMember(
	ctx context.Context,
	params *model.ChannelAddMember,
) (model.GetMember, error) {

	var member model.GetMember

	err := db.Pool.QueryRow(ctx, `
		WITH create_kit AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id, member_role)
			VALUES ($1, 'channel', $2, 'member')
			RETURNING chat_id, member_id, member_role
		),
		user_info AS(
			SELECT users.login, files.url AS avatar_url
			FROM users 
			JOIN users_profile prof ON prof.user_id = users.id
			LEFT JOIN public_files files ON files.id = prof.avatar_id
			WHERE users.id = $2
		)
		SELECT 
			kit.chat_id, kit.member_id, kit.member_role,
			usr.login, usr.avatar_url
		FROM create_kit kit
		CROSS JOIN user_info usr

	`, params.ChatID, params.NewMemberID).Scan(
		&member.ChatID, &member.UserID, &member.UserRole,
		&member.UserLogin, &member.UserAvatarURL,
	)
	if err != nil {
		return member, domain.ErrInternalServerError
	}
	return member, nil
}

// ADD Добавить  ФУНКЦИИ РАЗНЫЕ !
// 0 - Просмотр заявок
// 1 - подтверждение заявок
// 2 - отклонение заявок
