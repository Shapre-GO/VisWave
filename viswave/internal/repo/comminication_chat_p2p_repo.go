package repo

import (
	"context"
	"database/sql"
	"errors"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type CommunicationChatP2PRepo struct{}

func NewCommunicationChatP2PRepo() *CommunicationChatP2PRepo {
	return &CommunicationChatP2PRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ЧАТА P2P ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Данный метод существует только для случаев если первым же сообщением человек
// Решит отправить файлы,чтобы не грузить их в бакет, сначала проверить вообще
// нет ли конфликта чатов
func (r *CommunicationChatP2PRepo) CheckAvailableChatP2P(
	ctx context.Context,
	aMemberID int64,
	bMemberID int64,
) (model.ChatID, error) {

	// 1 - проверка сразу что в сервисе не перепутали
	memberA := aMemberID
	memberB := bMemberID

	if aMemberID > bMemberID {
		memberA = bMemberID
		memberB = aMemberID
	}

	// 2 - Делаем запрос проверку
	var chatID model.ChatID

	err := db.Pool.QueryRow(ctx, `
		SELECT id FROM chat_p2p 
		WHERE a_member = $1 AND b_member = $2
	`, memberA, memberB).Scan(&chatID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return chatID, nil
		}
		return chatID, domain.ErrInternalServerError
	}
	return chatID, domain.ErrFailedChatConflic
}

// BATCH + CTE
func (r *CommunicationChatP2PRepo) FindByUserIDChatP2P(
	ctx context.Context,
	currentUserID int64,
	recipienUserID int64,
) (model.GetChatP2P, []model.ParsingPrivateFile, error) {
	////===================================================//|
	///===== ВХОДЯЩАЯ ПРОВЕРКА ПОРЯДКА ПОЛЬЗОВАТЕЛЕЙ =====///|
	//===================================================////|

	memberA := currentUserID
	memberB := recipienUserID

	if currentUserID > recipienUserID {
		memberA = recipienUserID
		memberB = currentUserID
	}
	////===================================================//|
	///====== ЗАПРОСЫ КОТОРЫЕ ИСПОЛЬЗУЮТСЯ В ФУНКЦИИ =====///|
	//===================================================////|

	// ($1 - recipienUserID, $2 - memberA, $3 - memberB)
	query_chat_panel := `
		SELECT 
			chat_p2p.id,
			public_files.url AS avatar_url,
			users.login, users.id
		FROM users 
		
		JOIN users_profile ON users_profile.user_id = users.id
		LEFT JOIN public_files ON public_files.id = users_profile.avatar_id
		LEFT JOIN chat_p2p 
			ON chat_p2p.a_member = $2 
			AND chat_p2p.b_member = $3
		WHERE users.id = $1
	`
	// ($1 - memberA, $2 - memberB, $3 - currentUserID, $4 - recipienUserID)
	query_get_messages := `
		WITH search_chat AS(
			SELECT id FROM chat_p2p
			WHERE a_member = $1 AND b_member = $2
		)
		SELECT 
			m.id, m.chat_id, m.text_content, 
			m.sender_id, m.updated_at, m.created_at,
			-- Files в другой запрос
			(cp.last_read_id >= m.id) AS is_read,
			(m.sender_id = $3) AS is_author
		FROM search_chat
		JOIN messages m ON m.chat_id = search_chat.id
		LEFT JOIN chat_participants cp 
			ON cp.chat_id = search_chat.id
			AND cp.member_id = $4
		ORDER BY m.id DESC
		LIMIT 50
	`
	// ($1 - memberA, $2 - memberB)
	query_get_files := `
		WITH search_chat AS(
			SELECT id FROM chat_p2p
			WHERE a_member = $1 AND b_member = $2
		),
		search_messages AS(
			SELECT m.id AS current_message_id
			FROM search_chat 
			JOIN messages m ON m.chat_id = search_chat.id
			ORDER BY m.id DESC
			LIMIT 50
		)
		SELECT
			sm.current_message_id,
			pf.id, pf.file_key, pf.title, pf.size, 
			pf.extension, pf.author_id, pf.created_at
		FROM search_messages sm

		JOIN message_files 
			ON message_files.message_id = sm.current_message_id
		JOIN private_files pf
			ON pf.id = message_files.file_id
	`

	////===================================================//|
	///=============== ФОРМИРОВАНИЕ ЗАПРОСА ==============///|
	//===================================================////|

	// ОБЩАЯ СТРУКТУРА ДЛЯ ПАРСИНГА КОНТЕНТА ТУДА
	chat := model.GetChatP2P{}
	messages := make([]model.GetMessage, 0, 50)
	var files []model.ParsingPrivateFile

	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	batch.Queue(query_chat_panel, recipienUserID, memberA, memberB)
	batch.Queue(query_get_messages, memberA, memberB, currentUserID, recipienUserID)
	batch.Queue(query_get_files, memberA, memberB)

	br := db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	////===================================================//|
	///================== ЧТЕНИЕ ЗАПРОСОВ ================///|
	//===================================================////|

	// === Читаем @query_chat_panel .....................
	err := br.QueryRow().Scan(
		&chat.ChatID, &chat.RecipienAvatarURL,
		&chat.RecipienLogin, &chat.RecipientID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return chat, files, domain.ErrNotFound
		}
		return chat, files, domain.ErrInternalServerError
	}
	// === Читаем @query_get_messages ...................
	rows_message, err := br.Query()
	if err != nil {
		return chat, files, domain.ErrInternalServerError
	}
	for rows_message.Next() {
		var message model.GetMessage

		err := rows_message.Scan(
			&message.ID, &message.ChatID, &message.TextContent,
			&message.SenderID, &message.UpdatedAt, &message.CreatedAt,
			&message.IsRead, &message.IsAuthor,
		)
		if err != nil {
			return chat, files, domain.ErrFailedToScanMessages
		}
		messages = append(messages, message)
	}
	if err := rows_message.Err(); err != nil {
		return chat, files, domain.ErrInternalServerError
	}
	rows_message.Close() // Зарытие перед переходом

	// === Читаем @query_get_files ......................
	rows_files, err := br.Query()
	if err != nil {
		return chat, files, domain.ErrInternalServerError
	}
	for rows_files.Next() {
		var file model.ParsingPrivateFile

		err := rows_files.Scan(
			&file.MessageID,
			&file.ID, &file.Key, &file.Title, &file.Size,
			&file.Extension, &file.AuthorID, &file.CreatedAt,
		)
		if err != nil {
			return chat, files, domain.ErrFailedToScanMessageFiles
		}
		files = append(files, file)
	}
	if err := rows_files.Err(); err != nil {
		return chat, files, domain.ErrInternalServerError
	}

	chat.Messages = messages
	return chat, files, nil
}

// в сервисе разобрать на GetMessage и WebSocketMessage
func (r *CommunicationChatP2PRepo) CreateChatP2P(
	ctx context.Context,
	currentUserID int64,
	params *model.CreateChatP2P,
) (model.Message, error) {

	////===================================================//|
	///===== ВХОДЯЩАЯ ПРОВЕРКА ПОРЯДКА ПОЛЬЗОВАТЕЛЕЙ =====///|
	//===================================================////|

	aMemberID := currentUserID
	bMemberID := params.RecipientID
	if aMemberID > bMemberID {
		aMemberID = params.RecipientID
		bMemberID = currentUserID
	}
	////===================================================//|
	///====== ОБЪЯВЛЕНИЕ ГЛАВНЫХ ПЕРЕМЕННЫХ ФУНКЦИИ ======///|
	//===================================================////|

	newMessage := model.Message{}

	////===================================================//|
	///============= ЗАПРОС В БД И ОБРАБОТКА =============///|
	//===================================================////|

	err := db.Pool.QueryRow(ctx, `
		WITH create_chat AS(
			INSERT INTO chats (creator_id)
			VALUES ($1) -- currentUserID
			RETURNING id
		),
		create_p2p AS(
			INSERT INTO chat_p2p (id, a_member, b_member)
			SELECT create_chat.id, $2, $3 -- aMemberID, bMemberID
			FROM create_chat
			RETURNING id
		),
		create_message AS(
			INSERT INTO messages (chat_id, text_content, sender_id)
			SELECT create_p2p.id, $4, $1 -- m.TextContent , currentUserID
			FROM create_p2p
			RETURNING 
				id      AS first_message_id,
				chat_id AS new_chat_id
		),
		update_chat_last_message AS(
			UPDATE chats 
			SET last_message_id = cm.first_message_id
			FROM create_message cm 
			RETURNING 
				cm.first_message_id AS first_message_id,
				cm.new_chat_id      AS new_chat_id
		),
		add_creator_part AS (
			INSERT INTO chat_participants (chat_id, target_type, member_id, last_read_id)
			SELECT uclm.new_chat_id, 'p2p', $1, uclm.first_message_id
			FROM update_chat_last_message uclm
			RETURNING 
				uclm.first_message_id AS first_message_id,
				uclm.new_chat_id      AS new_chat_id
		),
		add_recipient_part AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id)
			SELECT acp.new_chat_id, 'p2p', $5
			FROM add_creator_part acp
			RETURNING 
				acp.first_message_id AS first_message_id,
				acp.new_chat_id      AS new_chat_id
		)
		SELECT 
			arp.first_message_id, arp.new_chat_id,
			messages.text_content, messages.sender_id, messages.updated_at, messages.created_at

		FROM add_recipient_part arp 
		JOIN messages ON messages.id = arp.first_message_id

	`, currentUserID, aMemberID, bMemberID, params.TextContent, params.RecipientID).Scan(
		&newMessage.ID, &newMessage.ChatID,
		&newMessage.TextContent, &newMessage.SenderID, &newMessage.UpdatedAt, &newMessage.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return newMessage, domain.ErrFailedChatConflict
		}
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return newMessage, domain.ErrUserNotFound
		}
		return newMessage, domain.ErrInternalServerError
	}
	return newMessage, nil
}

// !! В СЕРВИСЕ СФОРМИРОВАТЬ ССЫЛКИ НА ФАЙЛЫ И ДОБАВИТЬ ИХ
func (r *CommunicationChatP2PRepo) AddMessageChatP2P(
	ctx context.Context,
	currentUserID int64,
	message *model.CreateMessage,
	files []model.CreatePrivateFile,
) (model.Message, []model.ParsingPrivateFile, error) {

	////===================================================//|
	///====== ОБЪЯВЛЕНИЕ ГЛАВНЫХ ПЕРЕМЕННЫХ ФУНКЦИИ ======///|
	//===================================================////|

	// -- Слайсы которые надо вставить
	titles, keys, sizes, extensions := privateFilesModelToArray(files)
	// -- Куда всё сохранять
	newMessage := model.Message{}
	newFiles := make([]model.ParsingPrivateFile, 0, len(files))
	////===================================================//|
	///============= ЗАПРОС В БД И ОБРАБОТКА =============///|
	//===================================================////|

	rows, err := db.Pool.Query(ctx, `
		-- То есть ли связь проверенно в @CheckAvailableChatP2P (Главное там сравнить id = передаваемому)
			WITH create_message AS(
				INSERT INTO messages (chat_id, text_content, sender_id)
				VALUES ($1, $2, $3)
				RETURNING id, chat_id
			),
			upload_files AS(
				INSERT INTO private_files (title, file_key, size, extension, author_id)
				SELECT file_title, file_key, file_size, file_extension, $3
				FROM UNNEST($4::text[], $5::text[], $6::bigint[], $7::text[]) 
					 AS x(file_title, file_key, file_size, file_extension)
				RETURNING id
			),
			message_kit_files AS(
				INSERT INTO message_files (message_id, file_id)
				SELECT create_message.id, upload_files.id
				FROM create_message
				CROSS JOIN upload_files
				RETURNING 1 -- чтобы не упало
			),
			update_chat AS(
				UPDATE chats 
				SET last_message_id = create_message.id
				FROM create_message
				WHERE chats.id = create_message.chat_id
				RETURNING chats.last_message_id AS message_id
			)
			SELECT 
				m.id, m.chat_id, m.text_content, m.sender_id,
				m.updated_at, m.created_at,
				m.id, pf.id, pf.file_key, pf.title, pf.size, pf.extension, pf.author_id, pf.created_at
			FROM update_chat uc 
			JOIN messages m ON m.id = uc.message_id
			LEFT JOIN message_files mf ON mf.message_id = m.id
			LEFT JOIN private_files pf ON pf.id = mf.file_id
	`,
		message.ChatID, message.TextContent, currentUserID,
		titles, keys, sizes, extensions)

	if err != nil {
		return newMessage, newFiles, domain.ErrInternalServerError
	}
	defer rows.Close()

	//messageReceived := false
	for rows.Next() {
		var fileMsgID, fileID, fileSize, fileAuthorID sql.NullInt64
		var fileKey, fileTitle, fileExtension sql.NullString
		var fileCreatedAt sql.NullTime

		err := rows.Scan(
			&newMessage.ID, &newMessage.ChatID, &newMessage.TextContent, &newMessage.SenderID,
			&newMessage.UpdatedAt, &newMessage.CreatedAt,
			&fileMsgID, &fileID, &fileKey, &fileTitle,
			&fileSize, &fileExtension, &fileAuthorID, &fileCreatedAt,
		)
		if err != nil {
			return newMessage, newFiles, domain.ErrFailedToScanMessages
		}
		if fileID.Valid {
			file := model.ParsingPrivateFile{
				MessageID: fileMsgID.Int64,
				ID:        fileID.Int64,
				Key:       fileKey.String,
				Title:     fileTitle.String,
				Size:      fileSize.Int64,
				Extension: fileExtension.String,
				AuthorID:  fileAuthorID.Int64,
				CreatedAt: fileCreatedAt.Time,
			}
			newFiles = append(newFiles, file)
		}
	}
	if err := rows.Err(); err != nil {
		return newMessage, newFiles, domain.ErrInternalServerError
	}
	return newMessage, newFiles, nil
}

func (r *CommunicationChatP2PRepo) DeleteChatP2P(
	ctx context.Context,
	userID int64,
	chatID int64,
) (model.WebSocketDeleteChatP2P, error) {

	var respond model.WebSocketDeleteChatP2P

	err := db.Pool.QueryRow(ctx, `
		WITH find_chat AS(
			SELECT 
				id AS chat_id,
				a_member, b_member

			FROM chat_p2p
			WHERE id = $1 AND (a_member = $2 OR b_member = $2)
		),
		delete_chat AS(
			DELETE FROM chats
			USING find_chat fc
			WHERE chats.id = fc.chat_id
		)
		SELECT chat_id, a_member, b_member
		FROM find_chat
	`, userID, chatID).Scan(&respond.ChatID, &respond.AMemberID, &respond.BMemberID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return respond, domain.ErrNotFound
		}
		return respond, domain.ErrInternalServerError
	}
	return respond, nil
}
