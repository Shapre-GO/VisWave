package repo

import (
	"context"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"
)

type CommunicationGroupChatRepo struct{}

func NewCommunicationGroupChatRepo() *CommunicationGroupChatRepo {
	return &CommunicationGroupChatRepo{}
}

func (r *CommunicationGroupChatRepo) CreateChatGroup(
	ctx context.Context,
	userID int64,
	params *model.CreateChatGroup,
) (model.GetChatGroup, error) {

	group := model.GetChatGroup{
		AvatarURL: nil,
	}

	err := db.Pool.QueryRow(ctx, `
		WITH create_chat AS(
			INSERT INTO chats (creator_id)
			VALUES ($1)
			RETURNING id 
		),
		create_group AS(
			INSERT INTO chat_groups_meta (chat_id, title, description, type_access)
			SELECT chat.id, $2, $3, $4
			FROM create_chat chat
			RETURNING chat_id, title, description, type_access
		),
		create_kit AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id, member_role)
			SELECT group.chat_id, 'group_chat', $1, 'owner'
			FROM create_group group
			RETURNING 1
		)
		SELECT 
			cg.chat_id, cg.title, cg.description, cg.type_access
		FROM create_group cg
	`, userID, params.Title, params.Description, params.TypeAccess).Scan(
		&group.ChatID, &group.Title, &group.Description, &group.TypeAccess,
	)
	if err != nil {
		return group, domain.ErrInternalServerError
	}
	return group, nil
}

func (r *CommunicationGroupChatRepo) UpdateChatGroupTextFields(
	ctx context.Context,
	fields *model.UpdateChannelTextFields,
) (model.UpdateChannelTextFields, error) {

	respond := model.UpdateChannelTextFields{}

	err := db.Pool.QueryRow(ctx, `
		UPDATE FROM chat_groups_meta cgm
		SET 
			title = COALESCE($1 ,cgm.title),
			description = COALESCE($2 ,cgm.description),
			type_access = COALESCE($3 ,cgm.type_access)
		
		WHERE chat_id = $4
		RETURNING chat_id, title, description, type_access
	`, fields.Title, fields.Description, fields.TypeAccess, fields.ChatID).Scan(
		&respond.Title, &respond.Description, &respond.TypeAccess, &respond.ChatID,
	)
	if err != nil {
		return respond, domain.ErrInternalServerError
	}
	return respond, nil
}

func (r *CommunicationGroupChatRepo) UpdateChatGroupAvatar(
	ctx context.Context,
	userID int64,
	chatID int64,
	avatar *model.UpdateChatGroupAvatar,
) (model.WebSocketUpdateChatGroupAvatar, error) {

	respond := model.WebSocketUpdateChatGroupAvatar{}

	err := db.Pool.QueryRow(ctx, `
		WITH add_file AS(
			INSERT INTO public_files (title, url, size, extension, author_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, url
		),
		group_up AS(
			UPDATE chat_groups_meta cgm
			SET avatar_file_id = add_file.id
			FROM add_file
			WHERE chat_id = $6
			RETURNING cgm.chat_id
		)
		SELECT 
			gu.chat_id, af.url
		FROM add_file af
		CROSS JOIN group_up gu

	`, avatar.Title, avatar.URL, avatar.Size, avatar.Extension, userID, chatID).Scan(
		&respond.ChatID, &respond.AvatarURL,
	)
	if err != nil {
		return respond, domain.ErrInternalServerError
	}
	return respond, nil
}

func (r *CommunicationGroupChatRepo) ChatGroupAddMember(
	ctx context.Context,
	params *model.ChatGroupAddMember,
) (model.GetMember, error) {

	respond := model.GetMember{}

	err := db.Pool.QueryRow(ctx, `
		WITH create_kit AS(
			INSERT INTO chat_participants (chat_id, target_type, member_id, member_role)
			VALUES ($1, 'chat_group', $2, 'member')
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
	`, params.ChatID, params.MemberID).Scan(
		&respond.ChatID, &respond.UserID, &respond.UserRole,
		&respond.UserLogin, &respond.UserAvatarURL,
	)
	if err != nil {
		return respond, domain.ErrInternalServerError
	}
	return respond, nil
}

func (r *CommunicationGroupChatRepo) DeleteChatGroup(
	ctx context.Context,
	chatID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		DELETE FROM chats
		WHERE id = $1
	`, chatID)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
