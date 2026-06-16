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

type ChatP2PRepo struct{ pool *pgxpool.Pool }

func NewChatP2PRepo(pool *pgxpool.Pool) *ChatP2PRepo {
	return &ChatP2PRepo{pool: pool}
}

func (r *ChatP2PRepo) CreateChat(
	ctx context.Context,
	userID int64,
	fields *model.CreateChatP2P,
) (*model.GetChatP2P, error) {

	a_member := userID
	b_member := fields.UserID
	if userID > fields.UserID {
		a_member = fields.UserID
		b_member = userID
	}

	panel := model.GetChatP2P{
		Messages: make([]*model.GetMessage, 0, 1),
	}
	firstMessage := &model.GetMessage{
		SenderID:    userID,
		TextContent: &fields.TextContent,
		UpdatedAt:   nil,
	}

	err := r.pool.QueryRow(ctx, `
		
		WITH create_chat AS(
			INSERT INTO chats (creator_id)
			VALUES ($1)
			RETURNING id, created_at
		),
		create_p2p AS(
			INSERT INTO chat_p2p (chat_id, a_member, b_member)
			SELECT create_chat.id, $2, $3
			FROM create_chat
		),
		create_kit AS (
			INSERT INTO chat_participants (chat_id, target_type, member_id)
			SELECT create_chat.id, 'p2p', $1
			FROM create_chat
			RETURNING chat_id 
		),
		create_kit2 AS (
			INSERT INTO chat_participants (chat_id, target_type, member_id)
			SELECT create_chat.id, 'p2p', $5
			FROM create_chat
			RETURNING 1 
		),
		create_message AS(
			INSERT INTO messages (chat_id, text_content, sender_id)
			SELECT create_kit.chat_id, $4, $1
			FROM create_kit
			RETURNING id, chat_id, sender_id, created_at
		)
		SELECT 
			mess.chat_id AS body_chat_id, users.login, prof.avatar_url,
			mess.id, mess.chat_id, mess.sender_id, mess.created_at

		FROM users 
		JOIN users_profile prof ON prof.user_id = users.id
		CROSS JOIN create_message mess
		CROSS JOIN create_kit2
		WHERE users.id = $5
	`, userID, a_member, b_member, fields.TextContent, fields.UserID).Scan(
		&panel.ChatID, &panel.UserLogin, &panel.AvatarURL,
		&firstMessage.ID, &firstMessage.ChatID, &firstMessage.SenderID, &firstMessage.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.ErrConflict
		}
		return nil, domain.ErrInternalServerError
	}
	panel.Messages = append(panel.Messages, firstMessage)

	return &panel, nil
}

func (r *ChatP2PRepo) GetAccessToChatForRedis(
	ctx context.Context,
	userID int64,
	chatID int64,
) (int, error) {

	var access bool

	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM chat_p2p
			WHERE id = $1 AND (a_member = $2 OR b_member = $2)
		)
	`, chatID, userID).Scan(&access)
	if err != nil {
		return 0, domain.ErrInternalServerError
	}
	if !access {
		return 0, nil
	}
	return 1, nil
}

func (r *ChatP2PRepo) AddMessage(
	ctx context.Context,
	userID int64,
	fields *model.SendMessage,
) (*model.GetMessage, error) {

	message := model.GetMessage{
		ChatID:      fields.ChatID,
		SenderID:    userID,
		TextContent: &fields.TextContent,
		UpdatedAt:   nil,
		FilesURL:    make([]string, 0, len(fields.FilesKey)),
	}

	err := r.pool.QueryRow(ctx, `
		WITH create_message AS(
			INSERT INTO messages(chat_id, text_content, sender_id)
			VALUES ($1, $2, $3)
			RETURNING id, created_at
		),
		add_files AS(
			INSERT INTO message_files (message_id, s3_key)
			SELECT create_message.id, x.files_key
			FROM UNNEST($4::text[]) AS x(files_key)
			CROSS JOIN create_message
			RETURNING 0 AS id, null::timestamptz AS created_at
		),
		update_chat AS(
			UPDATE chats
			SET last_message_id = create_message.id
			FROM create_message
			WHERE chats.id = $1
			RETURNING 0 AS id, null::timestamptz AS created_at
		)
		SELECT id, created_at FROM create_message
		UNION ALL 
		SELECT id, created_at FROM add_files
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

// Возвращает айди удалёного сообщения
func (r *ChatP2PRepo) DeleteMessage(
	ctx context.Context,
	userID int64,
	messageID int64,
) (*model.WebSocketDeletedMessage, error) {

	var deleted model.WebSocketDeletedMessage

	err := r.pool.QueryRow(ctx, `
		WITH get_files AS(
			SELECT files.s3_key AS keys, messages.id AS message_id
			FROM messages
			LEFT JOIN message_files files ON files.message_id = messages.id
			WHERE messages.id = $1 AND messages.sender_id = $2
		),
		save_files AS (
			INSERT INTO deleted_private_files (keys)
			SELECT get_files.keys
			FROM get_files
			WHERE get_files.keys IS NOT NULL
			RETURNING 0 AS id, 0 AS chat_id
		),
		delete_message AS(
			DELETE FROM messages 
			USING get_files
			WHERE id = get_files.message_id
			RETURNING messages.id AS id, messages.chat_id AS chat_id
		)
		SELECT id, chat_id FROM delete_message
		UNION ALL
		SELECT id, chat_id FROM save_files
		WHERE id > 0
		
	`,
		messageID, userID).Scan(&deleted.MessageID, &deleted.ChatID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}
	return &deleted, nil
}

func (r *ChatP2PRepo) GetP2PChat(
	ctx context.Context,
	userID int64,
	chatID int64,
) (*model.GetChatP2P, error) {

	// ОБЩАЯ СТРУКТУРА И МАПА ДЛЯ СОПОСТАВЛЕНИЯ
	chat := model.GetChatP2P{
		Messages: make([]*model.GetMessage, 0, 50),
	}
	msgMap := make(map[int64]*model.GetMessage, 50)

	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	// -- Получение шапки
	batch.Queue(`
		SELECT users.id, users.login, prof.avatar_url
		FROM chat_participants kit

		JOIN users ON users.id = kit.member_id
		JOIN users_profile prof ON prof.user_id = kit.member_id

		WHERE kit.chat_id = $1 AND kit.member_id != $2
	`, chatID, userID)

	// -- Получение тел сообщений (без файлов)
	batch.Queue(`
		SELECT id, text_content, sender_id, updated_at, created_at
		FROM messages 
		WHERE chat_id = $1
		ORDER BY id DESC
		LIMIT 50
	`, chatID)

	// -- Получение файлов сообщений (без тела)
	batch.Queue(`
		WITH get_messages AS(
			SELECT id
			FROM messages 
			WHERE chat_id = $1
			ORDER BY id DESC
			LIMIT 50
		)
		SELECT mess.id, files.s3_key
		FROM get_messages mess 
		JOIN message_files files ON files.message_id = mess.id
	`, chatID)

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ЧТЕНИЕ ЗАПРОСОВ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_____________________________________________________/

	// === Читаем @Получение шапки
	err := br.QueryRow().Scan(
		&chat.UserID, &chat.UserLogin, &chat.AvatarURL,
	)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	// === Читаем @Получение тел сообщений (без файлов)
	rows_message, err := br.Query()
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	for rows_message.Next() {
		mess := &model.GetMessage{FilesURL: make([]string, 0)}

		err := rows_message.Scan(
			&mess.ID, &mess.TextContent, &mess.SenderID, &mess.UpdatedAt, &mess.CreatedAt,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}
		chat.Messages = append(chat.Messages, mess)
		msgMap[mess.ID] = mess
	}
	if err := rows_message.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	rows_message.Close()
	// === Читаем @Получение файлов сообщений (без тела)
	rows_files, err := br.Query()
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	for rows_files.Next() {
		var msgID int64
		var file string

		err := rows_files.Scan(
			&msgID, &file,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}

		if msg, exists := msgMap[msgID]; exists {
			msg.FilesURL = append(msg.FilesURL, file)
		}
	}
	if err := rows_files.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}

	return &chat, nil
}

// Написать методы :
// 	1 - Для получения списка участников
// 	2 - Для добавления участников
// 	3 - Для отработки инвайтов
// 	4 - Для поиска канала в ленте
// 	5 - Для удаления участника
// 	6 - Для удаления чужого сообщения
