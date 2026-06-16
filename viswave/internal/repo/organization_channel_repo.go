package repo

import (
	"context"
	"errors"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
)

type OrganizationChannelRepo struct{}

func NewOrganizationChannelRepo() *OrganizationChannelRepo {
	return &OrganizationChannelRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОПЕРАЦИИ НАД ТАРГЕТОМ КАНАЛА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОРГАНИЗАЦИЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationChannelRepo) CreateOrganizationChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateOrgTargetChannel,
) (model.GetOrgTargetChannel, error) {

	channel := model.GetOrgTargetChannel{
		AvatarURL:   nil,
		SomeUnread:  false,
		CanWrite:    true,
		CanModerate: true,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_members mem
			JOIN org_roles roles ON roles.active_role = mem.user_role
			JOIN organizations org ON org.id = mem.org_id
			WHERE 
				mem.org_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_org_chat')::boolean
				AND org.channel_id IS NULL
		),
		create_channel AS(
			INSERT INTO org_channels (org_id, title, description)
			SELECT $1, $3, $4
			FROM check_rights
			RETURNING id, title, description, created_at
		),
		add_channel AS(
			UPDATE organizations
			SET channel_id = channel.id
			FROM create_channel channel
			WHERE organizations.id = $1 
			RETURNING channel.id AS id
		),
		user_kit_channel AS(
			INSERT INTO org_channel_members (channel_id, user_id, can_write, can_moderate)
			SELECT channel.id, $2, TRUE, TRUE
			FROM add_channel channel
			RETURNING 1
		)
		SELECT 
			channel.id, channel.title, channel.description, channel.created_at
		FROM create_channel channel
	`, fields.TargetID, userID, fields.Title, fields.Description).Scan(
		&channel.ID, &channel.Title, &channel.Description, &channel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

func (r *OrganizationChannelRepo) DeleteOrganizationChannel(
	ctx context.Context,
	userID int64,
	orgID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_members mem
			JOIN org_roles roles ON roles.active_role = mem.user_role
			WHERE 
				mem.org_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_org_chat')::boolean
		),
		update_org AS(
			UPDATE organizations 
			SET channel_id = NULL
			WHERE id = $1 AND EXISTS(SELECT 1 FROM check_rights)
			RETURNING channel_id
		)
		DELETE FROM org_channels
		USING update_org 
		WHERE org_channels.id = update_org.channel_id
		
	`, orgID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationChannelRepo) EditOrganizationChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateOrgTargetChannel,
) (model.GetUpdatedTargetChannel, error) {

	channel := model.GetUpdatedTargetChannel{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org.channel_id AS channel_id 
			FROM org_members mem
			JOIN org_roles roles ON roles.active_role = mem.user_role 
			JOIN organizations org ON org.id = mem.org_id
			WHERE 
				mem.org_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_org_chat')::boolean
				AND org.channel_id IS NOT NULL
		)
		UPDATE org_channels channel
		SET 
			title = COALESCE($3 ,channel.title),
			description = COALESCE($4 ,channel.description)
		FROM check_rights rights
		WHERE channel.id = rights.channel_id
		RETURNING id, title, description
	`, fields.TargetID, userID, fields.Title, fields.Description).Scan(
		&channel.ID, &channel.Title, &channel.Description,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СТРУКТУРЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationChannelRepo) CreateStructureChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateOrgTargetChannel,
) (model.GetOrgTargetChannel, error) {

	channel := model.GetOrgTargetChannel{
		AvatarURL:  nil,
		SomeUnread: false,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org_st.org_id AS org_id
			FROM org_structures_members mem
			JOIN structure_roles roles ON roles.active_role = mem.user_role
			JOIN org_structures org_st ON org_st.id = mem.structure_id
			WHERE 
				mem.structure_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_structure_chats')::boolean
				AND org_st.channel_id IS NULL
		),
		create_channel AS(
			INSERT INTO org_channels (org_id, title, description)
			SELECT rights.org_id, $3, $4
			FROM check_rights rights
			RETURNING id, title, description, created_at
		),
		add_channel AS(
			UPDATE org_structures
			SET channel_id = channel.id
			FROM create_channel channel
			WHERE org_structures.id = $1 
			RETURNING channel.id AS id
		),
		user_kit_channel AS(
			INSERT INTO org_channel_members (channel_id, user_id)
			SELECT channel.id, $2
			FROM add_channel channel
			RETURNING 1
		)
		SELECT 
			channel.id, channel.title, channel.description, channel.created_at
		FROM create_channel channel
	`, fields.TargetID, userID, fields.Title, fields.Description).Scan(
		&channel.ID, &channel.Title, &channel.Description, &channel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

func (r *OrganizationChannelRepo) DeleteStructureChannel(
	ctx context.Context,
	userID int64,
	structureID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_structures_members mem
			JOIN structure_roles roles ON roles.active_role = mem.user_role
			WHERE 
				mem.structure_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_structure_chats')::boolean
		),
		update_structure AS(
			UPDATE org_structures 
			SET channel_id = NULL
			WHERE id = $1 AND EXISTS(SELECT 1 FROM check_rights)
			RETURNING channel_id
		)
		DELETE FROM org_channels
		USING update_structure
		WHERE org_channel.id = update_structure.channel_id
		
	`, structureID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationChannelRepo) EditStructureChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateOrgTargetChannel,
) (model.GetUpdatedTargetChannel, error) {

	channel := model.GetUpdatedTargetChannel{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org_str.channel_id AS channel_id 
			FROM org_structures_members mem
			JOIN structure_roles roles ON roles.active_role = mem.user_role 
			JOIN org_structures org_str ON org_str.id = mem.structure_id
			WHERE 
				mem.structure_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_structure_chats')::boolean
				AND org_str.channel_id IS NOT NULL
		)
		UPDATE org_channels channel
		SET 
			title = COALESCE($3 ,channel.title),
			description = COALESCE($4 ,channel.description)
		FROM check_rights rights
		WHERE channel.id = rights.channel_id
		RETURNING id, title, description
	`, fields.TargetID, userID, fields.Title, fields.Description).Scan(
		&channel.ID, &channel.Title, &channel.Description,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СЕКЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationChannelRepo) CreateSectionChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateOrgTargetChannel,
) (model.GetOrgTargetChannel, error) {

	channel := model.GetOrgTargetChannel{
		AvatarURL:  nil,
		SomeUnread: false,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org_sec.org_id AS org_id
			FROM org_sections_members mem
			JOIN section_roles roles ON roles.active_role = mem.user_role
			JOIN org_sections org_sec ON org_sec.id = mem.section_id
			WHERE 
				mem.section_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_section_chats')::boolean
				AND org_sec.channel_id IS NULL
		),
		create_channel AS(
			INSERT INTO org_channels (org_id, title, description)
			SELECT rights.org_id, $3, $4
			FROM check_rights rights
			RETURNING id, title, description, created_at
		),
		add_channel AS(
			UPDATE org_sections
			SET channel_id = channel.id
			FROM create_channel channel
			WHERE org_sections.id = $1 
			RETURNING channel.id AS id
		),
		user_kit_channel AS(
			INSERT INTO org_channel_members (channel_id, user_id)
			SELECT channel.id, $2
			FROM add_channel channel
			RETURNING 1
		)
		SELECT 
			channel.id, channel.title, channel.description, channel.created_at
		FROM create_channel channel
	`, fields.TargetID, userID, fields.Title, fields.Description).Scan(
		&channel.ID, &channel.Title, &channel.Description, &channel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

func (r *OrganizationChannelRepo) DeleteSectionChannel(
	ctx context.Context,
	userID int64,
	sectionID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		WITH check_rights AS(
			SELECT 1 FROM org_sections_members mem
			JOIN section_roles roles ON roles.active_role = mem.user_role
			WHERE 
				mem.section_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_section_chats')::boolean
		),
		update_section AS(
			UPDATE org_sections 
			SET channel_id = NULL
			WHERE id = $1 AND EXISTS(SELECT 1 FROM check_rights)
		)
		DELETE FROM org_channels 
		USING update_section
		WHERE org_channels.id = update_section.channel_id

	`, sectionID, userID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *OrganizationChannelRepo) EditSectionChannel(
	ctx context.Context,
	userID int64,
	fields *model.CreateOrgTargetChannel,
) (model.GetUpdatedTargetChannel, error) {

	channel := model.GetUpdatedTargetChannel{}

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT org_sec.channel_id AS channel_id 
			FROM org_sections_members mem
			JOIN section_roles roles ON roles.active_role = mem.user_role 
			JOIN org_sections org_sec ON org_sec.id = mem.section_id
			WHERE 
				mem.section_id = $1 AND mem.user_id = $2
				AND (roles.permissions ->> 'can_manage_section_chats')::boolean
				AND org_sec.channel_id IS NOT NULL
		)
		UPDATE org_channels channel
		SET 
			title = COALESCE($3 ,channel.title),
			description = COALESCE($4 ,channel.description)
		FROM check_rights rights
		WHERE channel.id = rights.channel_id
		RETURNING id, title, description
	`, fields.TargetID, userID, fields.Title, fields.Description).Scan(
		&channel.ID, &channel.Title, &channel.Description,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПОЛЬЗОВАТЕЛЬСКИЕ ОПЕРАЦИИ С КАНАЛОМ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ВСТУПЛЕНИЕ В КАНАЛ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationChannelRepo) JoinTooTargetChannel(
	ctx context.Context,
	userID int64,
	params *model.JoinTooTargetChannel,
) (model.OrgChannelID, error) {

	var channel model.OrgChannelID

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			-- Вступление именно в организацию
			SELECT org.channel_id AS channel_id
			FROM org_members mem
			JOIN organizations org ON org.id = mem.org_id
			WHERE
				$1 = 'organization' 
				AND mem.org_id = $2 AND mem.user_id = $3
				AND org.channel_id IS NOT NULL

			UNION ALL -- СКЛЕЙКА ТУТ ИБО ВИДНО ХРЕНОВО

			-- Вступление именно в структуру
			SELECT org_str.channel_id AS channel_id
			FROM org_structures_members mem
			JOIN org_structures org_str ON org_str.id = mem.structure_id
			WHERE
				$1 = 'structure' 
				AND mem.structure_id = $2 AND mem.user_id = $3
				AND org_str.channel_id IS NOT NULL 

			UNION ALL -- СКЛЕЙКА ТУТ ИБО ВИДНО ХРЕНОВО

			-- Вступление именно в секцию
			SELECT org_sec.channel_id AS channel_id
			FROM org_sections_members mem
			JOIN org_sections org_sec ON org_sec.id = mem.section_id
			WHERE
				$1 = 'section' 
				AND mem.section_id = $2 AND mem.user_id = $3
				AND org_sec.channel_id IS NOT NULL
		)
		INSERT INTO org_channel_members (channel_id, user_id, status)
		SELECT rights.channel_id, $3, 'active'
		FROM check_rights rights
		-- возвращаем канал в состояние актива (чтобы показать в панеле)
		ON CONFLICT (channel_id, user_id) DO UPDATE SET status = 'active'
		RETURNING channel_id

	`, params.TargetType, params.TargetID, userID).Scan(&channel)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotAccessRights
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СОКРЫТИЕ КАНАЛА ДЛЯ ПОЛЬЗОВАТЕЛЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (r *OrganizationChannelRepo) SetInvisibleTargetChannel(
	ctx context.Context,
	userID int64,
	channelID int64,
) (model.InvisibleOrgChannelID, error) {

	var channel model.InvisibleOrgChannelID

	err := db.Pool.QueryRow(ctx, `
		UPDATE org_channel_members
		SET status = 'invisible'
		WHERE channel_id = $1 AND user_id = $2
		RETURNING channel_id
	`, channelID, userID).Scan(&channel)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return channel, domain.ErrNotFound
		}
		return channel, domain.ErrInternalServerError
	}
	return channel, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СООБЩЕНИЯ В КАНАЛЕ (КОМНАТАХ) ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (r *OrganizationChannelRepo) SendTargetRoomMessage(
	ctx context.Context,
	userID int64,
	fields *model.SendOrgTargetMessages,
	files []model.CreatePrivateFile,
) (model.GetOrgRoomMessage, error) {

	message := model.GetOrgRoomMessage{
		Files:       make([]model.GetPrivateFile, len(files)),
		RoomID:      fields.RoomID,
		TextContent: fields.TextContent,
		UserID:      userID,
	}
	titles, key, sizes, extensions := privateFilesModelToArray(files)

	err := db.Pool.QueryRow(ctx, `
		WITH check_rights AS(
			SELECT 1
			FROM org_room room
			JOIN org_channel_members chan_mem 
				ON chan_mem.channel_id = room.channel_id
				AND chan_mem.user_id = $1
				AND chan_mem.status = 'active'
				AND chan_mem.can_write = TRUE
			
			WHERE 
				room.id = $2 
				AND EXISTS (SELECT 1 FROM org_room_members WHERE room_id = $2 AND user_id = $1)	
		),
		add_message AS(
			INSERT INTO org_messages (room_id, text_content, sender_id)
			SELECT $2, $3, $1
			FROM check_rights 
			RETURNING id, created_at
		),
		add_files AS(
			INSERT INTO org_message_files (message_id, title, s3_key, sized, extension)
			SELECT mess.id, x.title, x.key, x.size, x.extension
			FROM add_message mess
			CROSS JOIN UNNEST(
				$4::text[], $5::text[], $6::bigint[], $7::text[]
			) AS x(title, key, size, extension)
			RETURNING 1
		)
		SELECT add_message.id, add_message.created_at, users.login, files.url
		FROM users 
		JOIN users_profile prof ON prof.user_id = users.id
		LEFT JOIN public_files files ON files.id = prof.avatar_id
		CROSS JOIN add_message 
		LEFT JOIN add_files ON TRUE
		WHERE users.id = $1

	`, userID, fields.RoomID, fields.TextContent, titles, key, sizes, extensions).Scan(
		&message.ID, &message.CreatedAt, &message.UserLogin, &message.UserAvatarURL,
	)
	if err != nil {
		return message, domain.ErrInternalServerError
	}
	return message, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СТРУКТУРЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ СЕКЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/
