package repository

import (
	"context"
	"errors"
	"time"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrganizationGeneralRepo struct{ pool *pgxpool.Pool }

func NewOrganizationGeneralRepo(pool *pgxpool.Pool) *OrganizationGeneralRepo {
	return &OrganizationGeneralRepo{pool: pool}
}

func (r *OrganizationGeneralRepo) CreateInviteLink(
	ctx context.Context,
	orgID int64,
	params *model.CreateInviteLink,
) error {

	result, err := r.pool.Exec(ctx, `
		INSERT INTO org_invite_links (link_hash, org_id, creator_id, expires_at, usage_limit)
		VALUES ($1, $2, $3, $4, $5)
	`)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationGeneralRepo) JoinLink(
	ctx context.Context,
	userID int64,
	linkHash string,
) (int64, error) {
	var orgID int64

	err := r.pool.QueryRow(ctx, `
		WITH find_hash AS(
			SELECT org_id, creator_id
			FROM org_invite_links
			WHERE 
				link_hash = $1 
				AND expires_at > NOW() 
				AND usage_limit >= 1
		),
		user_kit_org AS(
			INSERT INTO org_members(org_id, user_id, user_role, invaitor_id)
			SELECT find_hash.org_id, $2, 'member', find_hash.creator_id
			FROM find_hash
			ON CONFLICT (org_id, user_id) DO NOTHING
			RETURNING org_id AS org_id
		),
		update_link AS(
			UPDATE org_invite_links
			SET usage_limit = usage_limit - 1
			WHERE link_hash = $1 AND EXISTS(SELECT 1 FROM user_kit_org)
			RETURNING 1
		) 
		SELECT user_kit_org.org_id 
		FROM user_kit_org
		CROSS JOIN update_link
	`, linkHash, userID).Scan(&orgID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, domain.ErrConflict
		}
		return 0, domain.ErrInternalServerError
	}
	return orgID, nil
}

func (r *OrganizationGeneralRepo) GetOrgChannels(
	ctx context.Context,
	userID int64,
	orgID int64,
) (*model.GetOrgChatPanel, error) {

	object := model.GetOrgChatPanel{
		Channels: make([]model.GetTargetChannel, 0),
	}

	rows, err := r.pool.Query(ctx, `
		SELECT 
			channel.id, channel.title, channel.description, channel.avatar_url,
			channel.last_message_id, channel.created_at, 
			channel_mem.can_write, channel_mem.can_moderate

		FROM org_channel_members channel_mem
		JOIN org_channels channel ON channel.id = channel_mem.channel_id

		WHERE 
			channel_mem.user_id = $1 AND channel_mem.status = 'active' 
			AND channel.org_id = $2
	`, userID, orgID)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		obj := model.GetTargetChannel{}

		err := rows.Scan(
			&obj.ID, &obj.Title, &obj.Description, &obj.AvatarURL,
			&obj.LastMessageID, &obj.CreatedAt,
			&obj.ChatCanWrite, &obj.ChatCanModerate,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}
		object.Channels = append(object.Channels, obj)
	}
	if err := rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}
	return &object, nil
}

func (r *OrganizationRepo) GetChannelRooms(
	ctx context.Context,
	channelID int64,
) (*model.GetTargetRooms, error) {

	objects := model.GetTargetRooms{
		Rooms: make([]model.GetTargetRoom, 0),
	}

	rows, err := r.pool.Query(ctx, `
        SELECT 
            id, title, is_main, last_message_id
        FROM org_room
        WHERE channel_id = $1
        ORDER BY is_main DESC, id ASC
    `, channelID)

	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		obj := model.GetTargetRoom{}
		err := rows.Scan(
			&obj.ID, &obj.Title, &obj.IsMain, &obj.LastMessageID,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}
		objects.Rooms = append(objects.Rooms, obj)
	}

	if err := rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}

	return &objects, nil
}

// AI
func (r *OrganizationRepo) GetRoomMessages(
	ctx context.Context,
	roomID int64,
	lastGet int64,
) (*model.GetRoomMessages, error) {

	objects := model.GetRoomMessages{
		Messages: make([]model.GetRoomMessage, 0),
	}

	msgMap := make(map[int64]*model.GetRoomMessage)
	msgOrder := make([]int64, 0)

	rows, err := r.pool.Query(ctx, `
		SELECT 
			msg.id, msg.room_id, msg.text_content, msg.sender_id, msg.updated_at, msg.created_at,
			f.s3_key
		FROM org_messages msg
		LEFT JOIN org_message_files f ON f.message_id = msg.id
		WHERE msg.room_id = $1 AND ($2 = 0 OR msg.id < $2)
		ORDER BY msg.id DESC
		LIMIT 50
	`, roomID, lastGet)

	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		var msgID int64
		var rID int64
		var textContent *string
		var senderID int64
		var updatedAt *time.Time
		var createdAt time.Time
		var s3Key *string // Может быть NULL из-за LEFT JOIN

		err := rows.Scan(
			&msgID, &rID, &textContent, &senderID, &updatedAt, &createdAt,
			&s3Key,
		)
		if err != nil {
			return nil, domain.ErrFailedScan
		}

		// Если сообщение обрабатывается впервые в цикле
		if _, ok := msgMap[msgID]; !ok {
			msg := model.GetRoomMessage{
				ID:          msgID,
				RoomID:      rID,
				TextContent: textContent,
				SenderID:    senderID,
				UpdatedAt:   updatedAt,
				CreatedAt:   createdAt,
				FilesURL:    make([]string, 0), // Гарантируем "[]" вместо null в JSON
			}
			msgMap[msgID] = &msg
			msgOrder = append(msgOrder, msgID)
		}

		// Если у сообщения нашелся прикрепленный файл, пушим его строку-ключ
		if s3Key != nil {
			msgMap[msgID].FilesURL = append(msgMap[msgID].FilesURL, *s3Key)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, domain.ErrInternalServerError
	}

	// Собираем слайс обратно в порядке сортировки Postgres
	for _, id := range msgOrder {
		objects.Messages = append(objects.Messages, *msgMap[id])
	}

	return &objects, nil
}

// AI
func (r *OrganizationRepo) SendMessage(
	ctx context.Context,
	senderID int64,
	fields *model.SendRoomMessage,
) (*int64, error) {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, domain.ErrInternalServerError
	}
	defer tx.Rollback(ctx)

	var messageID int64

	// 1. Создаем сообщение и обновляем счетчики в комнате и канале
	err = tx.QueryRow(ctx, `
		WITH insert_msg AS (
			INSERT INTO org_messages (room_id, text_content, sender_id)
			VALUES ($1, $2, $3)
			RETURNING id
		),
		upd_room AS (
			UPDATE org_room
			SET last_message_id = (SELECT id FROM insert_msg)
			WHERE id = $1
			RETURNING channel_id, last_message_id
		)
		UPDATE org_channels
		SET last_message_id = (SELECT last_message_id FROM upd_room)
		WHERE id = (SELECT channel_id FROM upd_room)
		RETURNING (SELECT id FROM insert_msg)
	`, fields.RoomID, fields.TextContent, senderID).Scan(&messageID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, domain.ErrInternalServerError
	}

	// 2. Если к сообщению прикреплены файлы, пишем их ключи S3
	if len(fields.FilesKey) > 0 {
		rows := make([][]any, len(fields.FilesKey))
		for i, key := range fields.FilesKey {
			// Название по умолчанию 'file', размер 0, расширение 'unknown' (заглушки под твою схему таблиц)
			rows[i] = []any{messageID, key, "file", 0, "unknown"}
		}

		_, err = tx.CopyFrom(
			ctx,
			pgx.Identifier{"org_message_files"},
			[]string{"message_id", "s3_key", "title", "sized", "extension"},
			pgx.CopyFromRows(rows),
		)
		if err != nil {
			return nil, domain.ErrInternalServerError
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.ErrInternalServerError
	}

	return &messageID, nil
}

// AI
func (r *OrganizationRepo) DeleteRoomMessage(
	ctx context.Context,
	roomID int64,
	messageID int64,
) error {

	result, err := r.pool.Exec(ctx, `
		DELETE FROM org_messages
		WHERE id = $1 AND room_id = $2
	`, messageID, roomID)

	if err != nil {
		return domain.ErrInternalServerError
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
