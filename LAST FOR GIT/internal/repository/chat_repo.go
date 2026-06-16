package repository

import (
	"context"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepo struct{ pool *pgxpool.Pool }

func NewChatRepo(pool *pgxpool.Pool) *ChatRepo {
	return &ChatRepo{pool: pool}
}

func (r *ChatRepo) GetMessages(
	ctx context.Context,
	userID int64,
	chatID int64,
	lastGet int64,
) ([]*model.GetMessage, error) {

	// ОБЩАЯ СТРУКТУРА И МАПА ДЛЯ СОПОСТАВЛЕНИЯ
	chat := make([]*model.GetMessage, 0, 50)
	msgMap := make(map[int64]*model.GetMessage, 50)

	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	// -- Получение тел сообщений (без файлов)
	batch.Queue(`
		SELECT id, text_content, sender_id, updated_at, created_at
		FROM messages 
		WHERE chat_id = $1 AND (id < $2 OR $2 = 0)
		ORDER BY id DESC
		LIMIT 50
	`, chatID, lastGet)

	// -- Получение файлов сообщений (без тела)
	batch.Queue(`
		WITH get_messages AS(
			SELECT id
			FROM messages 
			WHERE chat_id = $1 AND (id < $2 OR $2 = 0)
			ORDER BY id DESC
			LIMIT 50
		)
		SELECT mess.id, files.s3_key
		FROM get_messages mess 
		JOIN message_files files ON files.message_id = mess.id
	`, chatID, lastGet)

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ЧТЕНИЕ ЗАПРОСОВ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_____________________________________________________/

	// ==== Читаем @Получение тел сообщений (без файлов)
	rows_message, err := br.Query()
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	for rows_message.Next() {
		msg := &model.GetMessage{FilesURL: make([]string, 0)}

		err := rows_message.Scan(
			&msg.ID, &msg.TextContent, &msg.SenderID, &msg.UpdatedAt, &msg.CreatedAt,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}
		chat = append(chat, msg)
		msgMap[msg.ID] = msg
	}
	if err := rows_message.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	rows_message.Close()
	// ==== Читаем @Получение файлов сообщений (без тела)
	rows_files, err := br.Query()
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	for rows_files.Next() {
		var fileMsgID int64
		var filekey string

		err := rows_files.Scan(
			&fileMsgID, &filekey,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}

		if msg, exists := msgMap[fileMsgID]; exists {
			msg.FilesURL = append(msg.FilesURL, filekey)
		}
	}
	if err := rows_files.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	return chat, nil
}
