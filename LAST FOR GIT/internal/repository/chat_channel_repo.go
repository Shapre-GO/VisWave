package repository

import (
	"context"
	"errors"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatChannelRepo struct{ pool *pgxpool.Pool }

func NewChatChannelRepo(pool *pgxpool.Pool) *ChatChannelRepo {
	return &ChatChannelRepo{pool: pool}
}

func (r *ChatChannelRepo) CreateChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateChatChannel,
) (*model.GetChatChannel, error) {

	channel := model.GetChatChannel{
		Rooms: make([]model.GetChatChannelRoom, 0, 1),
	}
	room := model.GetChatChannelRoom{
		IsMain:            true,
		SomeUnread:        false,
		Title:             "New Room",
		TypeAccess:        "public",
		TypeCommunication: "rights",
		LastReadID:        0,
		CanWrite:          true,
		CanModerate:       true,
	}

	err := r.pool.QueryRow(ctx, `
		WITH create_chat_channel AS(
			INSERT INTO chats(creator_id)
			VALUES ($1)
			RETURNING id, created_at
		),
		create_channel AS NOT MATERIALIZED(
			INSERT INTO chat_groups_meta(chat_id, title, avatar_url, type_access)
			SELECT chat.id, $2, $3, $4
			FROM create_chat_channel chat
			RETURNING 1
		),
		channel_kit_user AS NOT MATERIALIZED(
			INSERT INTO chat_participants(chat_id, target_type, member_id, is_member, can_moderate)
			SELECT chat.id, 'channel', $1, TRUE, TRUE
			FROM create_chat_channel chat
			RETURNING 1
		),
		create_chat_room AS NOT MATERIALIZED (
			INSERT INTO chats(creator_id)
			VALUES ($1)
			RETURNING id, created_at
		),
		create_room AS NOT MATERIALIZED(
			INSERT INTO chat_channels_rooms(chat_id, channel_id, is_main, type_access, type_communication)
			SELECT room_chat.id, channel_chat.id, TRUE, 'public', 'rights'
			FROM create_chat_room room_chat, create_chat_channel channel_chat
			RETURNING 1
		),
		room_kit_user AS NOT MATERIALIZED(
			INSERT INTO chat_participants(chat_id, target_type, member_id, is_member, can_moderate)
			SELECT chat.id, 'room', $1, TRUE, TRUE
			FROM create_chat_room chat
			RETURNING 1
		)
		SELECT 
			channel.id, channel.created_at,
			room.id, room.created_at
		FROM create_chat_channel channel
		CROSS JOIN create_chat_room room
	`, userID, fields.Title, channel.AvatarURL, channel.TypeAccess).Scan(
		&channel.ID, &channel.CreatedAt,
		&room.ID, &room.CreatedAt,
	)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	room.ChannelID = channel.ID
	channel.Rooms = append(channel.Rooms, room)

	return &channel, nil
}

func (r *ChatChannelRepo) GetAccessToChatForRedis(
	ctx context.Context,
	userID int64,
	chatID int64,
) (*model.ParsingChatRights, error) {

	rights := model.ParsingChatRights{
		ChatID: chatID,
	}
	err := r.pool.QueryRow(ctx, `
		SELECT kit.can_write, kit.can_moderate
		FROM chats -- Тут в два захода из-за RESTRICT на kit, ибо можно случайно инвалид записать
		JOIN chat_participants kit ON kit.chat_id = chats.id
		WHERE chats.id = $1 AND kit.is_member = TRUE
	`,
		chatID, userID).Scan(
		&rights.CanWrite, &rights.CanModerate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &rights, nil
}

func (r *ChatChannelRepo) AddMessage(
	ctx context.Context,
	userID int64,
	fields *model.SendMessage,
) (*model.GetMessage, error) {

	message := model.GetMessage{
		ChatID:      fields.ChatID,
		SenderID:    userID,
		FilesURL:    make([]string, 0, len(fields.FilesKey)),
		TextContent: &fields.TextContent,
		UpdatedAt:   nil,
	}

	err := r.pool.QueryRow(ctx, `
		WITH create_message AS(
			INSERT INTO messages (chat_id, text_content, sender_id)
			VALUES ($1, $2, $3)
			RETURNING id, created_at
		),
		upload_files AS(
			INSERT INTO message_files(message_id, s3_key)
			SELECT mess.id, x.keys
			FROM UNNEST($4::text[]) AS x(keys)
			CROSS JOIN create_message mess
			RETURNING 0 AS id, null::timestamptz AS created_at
		),
		update_chat AS(
			UPDATE chats
			SET last_message_id = mess.id
			FROM create_message mess
			WHERE chats.id = $1
			RETURNING 0 AS id, null::timestamptz AS created_at
		)
		SELECT id, created_at FROM create_message
		UNION ALL 
		SELECT id, created_at FROM upload_files
		UNION ALL 
		SELECT id, created_at FROM update_chat
		WHERE id > 0
	`,
		fields.ChatID, fields.TextContent, userID, fields.FilesKey).Scan(
		&message.ID, &message.CreatedAt,
	)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	return &message, nil
}

func (r *ChatChannelRepo) GetChatChannel(
	ctx context.Context,
	userID int64,
	chatID int64,
) (*model.GetChatChannel, error) {

	// ОБЩАЯ СТРУКТУРА
	chat := model.GetChatChannel{
		ID:    chatID,
		Rooms: make([]model.GetChatChannelRoom, 1),
	}
	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	// -- Получение шапки
	batch.Queue(`
		SELECT 
			channel.title, channel.avatar_url, channel.description, channel.type_access, 
			chats.created_at
		FROM chat_channels_meta channel
		JOIN chats ON chats.id = channel.chat_id

		WHERE channel.chat_id = $1
	`, chatID, userID)

	// -- Получение всех комнат и прав в них
	batch.Queue(`
		SELECT 
			room.channel_id, room.chat_id, room.is_main, room.title, room.type_access, room.type_communication,
			chats.created_at, 
			kit.last_read_id,
			(chats.last_message_id > kit.last_read_id) AS some_unread,
			kit.can_write, kit.can_moderate

		FROM chat_channels_rooms room
		JOIN chats ON chats.id = room.chat_id
		LEFT JOIN chat_participants kit 
			ON kit.chat_id = room.chat_id
			AND kit.user_id = $2

		WHERE 
			room.channel_id = $1 -- ниже проверяю что если приватка, то нужно быть участником
			AND (room.type = 'public' OR kit.is_member = TRUE)
	`, chatID, userID)

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()
	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ЧТЕНИЕ ЗАПРОСОВ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_____________________________________________________/

	// ==== Читаем @Получение шапки
	err := br.QueryRow().Scan(
		&chat.Title, &chat.AvatarURL, &chat.Description, &chat.TypeAccess, &chat.CreatedAt,
	)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	// ==== Читаем @Получение всех комнат и прав в них
	rows_room, err := br.Query()
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	for rows_room.Next() {
		var room model.GetChatChannelRoom

		err := rows_room.Scan(
			&room.ChannelID, &room.ID, &room.IsMain, &room.Title, &room.TypeAccess, &room.TypeCommunication,
			&room.CreatedAt,
			&room.LastReadID,
			&room.SomeUnread,
			&room.CanWrite, &room.CanModerate,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}
		chat.Rooms = append(chat.Rooms, room)
	}
	if err := rows_room.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	return &chat, nil
}
