package repo

import (
	"context"
	"errors"
	"log"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
)

type UserContentRepo struct{}

func NewUserContentRepo() *UserContentRepo {
	return &UserContentRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПОЛЬЗОВАТЕЛЬСКОГО ПРОФИЛЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Получение шапки профиля. @users @users_profile
//   - В Сервисе добавить флаг isOWNER BOOL
func (r *UserContentRepo) GetUserProfileHeader(
	ctx context.Context,
	userID int64,
) (model.GetUserProfile, error) {

	profile := model.GetUserProfile{}

	err := db.Pool.QueryRow(ctx, `
		-- Собираем информацию о профиле пользователя
		SELECT 
			up.user_id, up.username, up.bio,
			up.count_follower, up.count_following,
			up.count_blog, up.count_post, up.count_topic, up.count_pin,

			pfiles.url,
			user.created_at

		FROM users_profile up

		LEFT JOIN public_files pfiles
			ON pfiles.id = up.avatar_id
		
		JOIN users user
			ON user.id = up.user_id
		
		WHERE up.user_id = $1

	`, userID).Scan(
		&profile.UserID, &profile.UserName, &profile.BIO,
		&profile.CountFollower, &profile.CountFollowing,
		&profile.CountBlog, &profile.CountPost, &profile.CountTopic, &profile.CountPin,
		&profile.AvatarUrl,
		&profile.CreatedAt,
	)

	if err != nil {
		return model.GetUserProfile{}, domain.ErrInternalServerError
	}

	return profile, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ПОЛЬЗОВАТЕЛЬСКОГО КОНТЕНТА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// === GetUserContent === BATHC
//
//	>> Собирает контент конкретного пользователя по таргету.
//		- Мапа сделана в самой функции. Приходит уже цельный
//		..массив контента с файлами и тегами в каждом контенте.
func (r *UserContentRepo) GetUserQueryContent(
	ctx context.Context,
	currentUserID int64, // Кто делает обращение?
	authorID int64, // Чей контент хотят получить?
	targetType string, // Какой тип контента?
	lastReadID int64, // Какой последний видели?
	getLimit int64, // Сколько контента выдать?
) ([]model.ParsingUserContent, error) {

	////===================================================//|
	///====== ЗАПРОСЫ КОТОРЫЕ ИСПОЛЬЗУЮТСЯ В ФУНКЦИИ =====///|
	//===================================================////|

	// ---- получение контента
	// 	>> ($1 - currentUserID, $2 - authorID, $3 - targetType, $4 lastReadID, $5 limit)
	query_content := `
		SELECT 
			uc.id, uc.target_type, uc.author_id, 
			uc.title, uc.description, uc.text_content,
			uc.count_like, uc.count_comment,
			uc.created_at,
			(uc.author_id = $1) AS is_author,
			(ucl.user_id IS NOT NULL) AS is_liked,
			pf.url AS avatar_url,
			u.login
		
		FROM users_content uc

		JOIN users_profile up
			ON up.user_id = uc.author_id
		
		LEFT JOIN public_files pf 
			ON pf.id = up.avatar_id
		
		JOIN users u
			ON u.id = uc.author_id
		
		LEFT JOIN users_content_likes ucl
			ON ucl.content_id = uc.id
			AND ucl.user_id = $1

		WHERE 
			uc.author_id = $2
			AND uc.target_type = $3
			-- Тут отработка любой ситуации (Хоть ноль, хоть null)
			AND uc.id < COALESCE(NULLIF($4, 0), 9223372036854775807)
		ORDER BY uc.id DESC LIMIT $5
	`
	// ---- получение файлов
	// 	>> ($1 - authorID, $2 - targetType, $3 lastReadID, $4 limit)
	query_files := `
		WITH content AS(
			SELECT id FROM users_content
			WHERE 
				author_id = $1 
				AND target_type = $2
				AND id < COALESCE(NULLIF($3, 0), 9223372036854775807)
			ORDER BY id DESC LIMIT $4 
		)
		SELECT 
			ucf.content_id,
			pf.url
		FROM content c
		LEFT JOIN user_content_files ucf ON ucf.content_id = c.id
		LEFT JOIN public_files pf ON pf.id = ucf.file_id
		ORDER BY c.id DESC
	`
	// ---- получение тегов
	// 	>> ($1 - authorID, $2 - targetType, $3 lastReadID, $4 limit)
	query_tags := `
		WITH content AS(
			SELECT id FROM users_content
			WHERE 
				author_id = $1 
				AND target_type = $2
				AND id < COALESCE(NULLIF($3, 0), 9223372036854775807)
			ORDER BY id DESC LIMIT $4 
		)
		SELECT 
			uch.content_id,
			uch.hashtag_tag
		FROM content c
		LEFT JOIN user_content_hashtags uch
			ON uch.content_id = c.id
		ORDER BY c.id DESC
	`

	////===================================================//|
	///=============== ФОРМИРОВАНИЕ ЗАПРОСА ==============///|
	//===================================================////|

	// ОБЩАЯ СТРУКТУРА ДЛЯ ПАРСИНГА КОНТЕНТА ТУДА
	contents := make([]model.ParsingUserContent, 0, getLimit)
	contentsMap := make(map[int64]*model.ParsingUserContent, getLimit)

	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	batch.Queue(query_content, currentUserID, authorID, targetType, lastReadID, getLimit)
	batch.Queue(query_files, currentUserID, targetType, lastReadID, getLimit)
	batch.Queue(query_tags, currentUserID, targetType, lastReadID, getLimit)

	br := db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	////===================================================//|
	///================== ЧТЕНИЕ ЗАПРОСОВ ================///|
	//===================================================////|

	// --- Читаем @query_content
	rows_content, err := br.Query()
	if err != nil {
		return contents, domain.ErrInternalServerError
	}
	for rows_content.Next() {
		var content model.ParsingUserContent

		err := rows_content.Scan(
			&content.ID, &content.TargetType, &content.AuthorID,
			&content.Title, &content.Description, &content.TextContent,
			&content.CountLikes, &content.CountComments,
			&content.CreatedAt,
			&content.IsAuthor,
			&content.AuthorAvatarURL,
			&content.AuthorLogin,
		)
		if err != nil {
			return []model.ParsingUserContent{}, domain.ErrFailedToScanContent
		}

		// -- Работаем над картой
		contents = append(contents, content)
		cLen := int64(len(contents) - 1)
		contentsMap[contents[cLen].ID] = &contents[cLen]
	}
	if err = rows_content.Err(); err != nil {
		return []model.ParsingUserContent{}, domain.ErrFailedToScanContent
	}
	rows_content.Close()

	// --- Читаем @query_files
	rows_files, err := br.Query()
	if err != nil {
		return contents, domain.ErrInternalServerError
	}
	for rows_files.Next() {
		var file model.ParsingContentFile

		err := rows_files.Scan(&file.ContentID, &file.URL)
		if err != nil {
			return []model.ParsingUserContent{}, domain.ErrFailedToScanFilesUrl
		}

		// -- Работаем над картой
		if content, ok := contentsMap[file.ContentID]; ok {
			content.FilesURLS = append(content.FilesURLS, file.URL)
		}
	}
	if err = rows_files.Err(); err != nil {
		return []model.ParsingUserContent{}, domain.ErrFailedToScanFilesUrl
	}
	rows_files.Close()

	// --- Читаем @query_tags
	rows_tags, err := br.Query()
	if err != nil {
		return contents, domain.ErrInternalServerError
	}
	for rows_tags.Next() {
		var tag model.ParsingContentHashtag

		err := rows_tags.Scan(&tag.ContentID, &tag.Tag)
		if err != nil {
			return []model.ParsingUserContent{}, domain.ErrFailedToScanHashTags
		}

		// -- Работаем над картой
		if content, ok := contentsMap[tag.ContentID]; ok {
			content.HashTags = append(content.HashTags, tag.Tag)
		}
	}
	if err := rows_tags.Err(); err != nil {
		return []model.ParsingUserContent{}, domain.ErrFailedToScanHashTags
	}

	return contents, nil
}

func (r *UserContentRepo) CreateUserContent(
	ctx context.Context,
	userID int64,
	content *model.CreateUserContent,
	files []model.CreatePublicFile,
) (model.ContentID, error) {

	var contentID model.ContentID

	// Формируем слайсы
	titles, urls, sizes, extensions := filesModelToArray(files)

	hashtags := make([]string, len(content.HashTags))
	copy(hashtags, content.HashTags)

	err := db.Pool.QueryRow(ctx, `

		WITH upload_files AS(
			INSERT INTO public_files 
				(title, url, size, extension, author_id)
			SELECT files_title, files_urls, files_sizes, files_extensions, $5
			FROM UNNEST($1::text[], $2::text[], $3::bigint[], $4::text[])
				AS x(files_title, files_urls, files_sizes, files_extensions)
			RETURNING id
		),
		upload_content AS(
			INSERT INTO users_content 
				(author_id, target_type, title, description, text_content)
			VALUES ($5, $6, $7, $8, $9) 
			RETURNING id
		),
		content_kit_files AS(
			INSERT INTO user_content_files (content_id, file_id)
			SELECT uc.id,uf.id
			FROM upload_content uc, upload_files uf
			RETURNING content_id
		),
		upload_hashtags AS(
			INSERT INTO hashtags (tag)
			SELECT h_tag
			FROM UNNEST($10::text[]) AS h(h_tag)
			ON CONFLICT (tag) DO UPDATE SET count_used = hashtags.count_used + 1 
		)

		INSERT INTO user_content_hashtags(content_id, hashtag_tag)
		SELECT upload_content.id, t.tag
		FROM 
			upload_content up,
			UNNEST($10::text[]) AS t(tag)

		ON CONFLICT (content_id, hashtag_tag) DO NOTHING 
		
		RETURNING content_id
		
	`,
		titles, urls, sizes, extensions, // $1-$4
		userID,              // $5
		content.TargetType,  // $6
		content.Title,       // $7
		content.Description, // $8
		content.TextContent, // $9
		hashtags,            // $10
	).Scan(
		&contentID,
	)

	if err != nil {
		log.Println("CreateUserContent : Failed Create content. ContentID: ", contentID, " | ERROR: ", err)
		return contentID, domain.ErrInternalServerError
	}

	return contentID, nil
}

func (r *UserContentRepo) DeleteUserContent(
	ctx context.Context,
	contentID int64,
	userID int64,
) error {

	result, err := db.Pool.Exec(ctx, `
		DELETE FROM users_content 
		WHERE id = $1 AND author_id = $2
	`, contentID, userID)

	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrFailedToDeleteContent
	}

	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ UPDATE МЕТОДЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_____________________________________________________/

// Обновление в рамках таблицы @users_content
func (r *UserContentRepo) UpdateUserContent(
	ctx context.Context,
	contentID int64,
	userID int64,
	params *model.ReqUpdateUserContent,
) error {

	result, err := db.Pool.Exec(ctx, `
		UPDATE users_content 
		SET 
			title = COALESCE($1, title),
			description = COALESCE($2, description),
			text_content = COALESCE($3, text_content)
		WHERE id = $4 AND author_id = $5
	`,
		params.Title, params.Description, params.TextContent,
		contentID, userID)

	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrFailedToUpdateContent
	}
	return nil
}

// === CheckUserContentFiles ===
//
//	>> Собирает айдишники всех существующих файлов в контенте
//	Как использовать:
//	1 - Запрашиваем с бд список всех айдишников файлов которые есть на контенте
//	2 - В сервисе уже проверям: -то что указал пользователь для удаления было в списке?
//	- Если да, то ок и грузим новые фотки в облако, если нужно идём удалять с СТЕ
func (r *UserContentRepo) CheckUserContentFiles(
	ctx context.Context,
	contentID int64,
	userID int64,
) (model.ContentFilesID, error) {

	var filesID model.ContentFilesID

	rows, err := db.Pool.Query(ctx, `
		SELECT ucf.file_id
		FROM user_content up
		JOIN user_content_files ucf
			ON ucf.content_id = up.id
		WHERE up.id = $1 AND up.author_id = $2
	`, contentID, userID)
	if err != nil {
		return filesID, domain.ErrInternalServerError
	}
	defer rows.Close()

	for rows.Next() {
		var fileID int64

		err := rows.Scan(&fileID)
		if err != nil {
			return filesID, domain.ErrFailedToScanFilesID
		}
		filesID = append(filesID, fileID)
	}
	return filesID, nil
}

// Обновление в рамках таблицы @user_content_files
func (r *UserContentRepo) UpdateUserContentFiles(
	ctx context.Context,
	contentID int64,
	userID int64,
	deleteFilesID []int64,
	newFiles []model.CreatePublicFile,
) error {
	// Формируем слайсы
	titles, urls, sizes, extensions := filesModelToArray(newFiles)

	result, err := db.Pool.Exec(ctx, `
		WITH upload_files AS(
			INSERT INTO public_files 
				(title, url, size, extension)
			SELECT files_title, files_urls, files_sizes, files_extensions, $5
			FROM UNNEST($1::text[], $2::text[], $3::bigint[], $4::text[])
				AS x(files_title, files_urls, files_sizes, files_extensions)
			RETURNING id
		),
		content_kit_files AS(
			INSERT INTO user_content_files (content_id, file_id)
			SELECT $6, up.id
			FROM upload_files up
		),
		delete_invalid_files AS(
			DELETE FROM user_content_files 
			WHERE content_id = $6 AND file_id = ANY($7::bigint[])
		)
		SELECT 1
	`,
		titles, urls, sizes, extensions, userID, // $1-$5
		contentID, newFiles, // $6-$7
	)
	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrFailedToUpdateContent
	}

	return nil
}

// Обновление в рамках таблицы @user_content_hashtags
func (r *UserContentRepo) UpdateUserContentTags(
	ctx context.Context,
	contentID int64,
	userID int64,
	deleteTags []string,
	newTags []string,
) error {

	result, err := db.Pool.Exec(ctx, `
		WITH delete_content_tags AS(
			DELETE FROM user_content_hashtags
			WHERE 
				content_id = $1 
				AND hashtag_tag = ANY($2::text[])
		),
		upload_tags AS(
			INSERT INTO hashtags (tag)
			SELECT tag
			FROM UNNEST($3::text[]) AS x(tag)
			ON CONFLICT (tag) DO UPDATE SET count_used = hashtags.count_used + 1
		),
		content_kit_tags AS(
			INSERT INTO user_content_hashtags (content_id, hashtag_tag)
			SELECT $1, tag
			FROM UNNEST($3::text[]) AS x(tag)
			ON CONFLICT (content_id, hashtag_tag) DO NOTHING
		)
		SELECT 1
	`, contentID, deleteTags, newTags)

	if err != nil {
		return domain.ErrInternalServerError
	}
	if result.RowsAffected() == 0 {
		return domain.ErrFailedToUpdateContent
	}

	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПОЛУЧЕНИЕ ЕДИНИЧНОГО КОНТЕНТА ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// 	>> Применение: Использовать после создания или для поиска глобального

func (r *UserContentRepo) GetUserSingleContent(
	ctx context.Context,
	contentID int64,
	userID int64,
) (model.ParsingUserContent, error) {

	////===================================================//|
	///====== ЗАПРОСЫ КОТОРЫЕ ИСПОЛЬЗУЮТСЯ В ФУНКЦИИ =====///|
	//===================================================////|

	// ---- получение контента

	query_content := `
		SELECT 
			uc.id, uc.target_type, uc.author_id, 
			uc.title, uc.description, uc.text_content,
			uc.count_like, uc.count_comment,
			uc.created_at,
			(uc.author_id = $2) AS is_author,
			pf.url AS avatar_url,
			u.login
		
		FROM users_content uc

		JOIN users_profile up
			ON up.user_id = uc.author_id
		
		LEFT JOIN public_files pf 
			ON pf.id = up.avatar_id
		
		JOIN users u
			ON u.id = uc.author_id

		WHERE uc.id = $1
	`
	// ---- получение файлов
	query_files := `
		SELECT pf.url
		FROM user_content_files ucf

		JOIN public_files pf
			ON ucf.file_id = pf.id

		WHERE ucf.content_id = $1
	`
	// ---- получение тегов
	query_tags := `
		SELECT hashtag_tag 
		FROM user_content_hashtags
		WHERE content_id = $1
	`
	////===================================================//|
	///=============== ФОРМИРОВАНИЕ ЗАПРОСА ==============///|
	//===================================================////|

	// ОБЩАЯ СТРУКТУРА ДЛЯ ПАРСИНГА КОНТЕНТА ТУДА
	content := model.ParsingUserContent{}

	// СОЗДАНИЕ БАТЧЕЙ
	batch := &pgx.Batch{}

	batch.Queue(query_content, contentID, userID)
	batch.Queue(query_files, contentID)
	batch.Queue(query_tags, contentID)

	br := db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	////===================================================//|
	///================== ЧТЕНИЕ ЗАПРОСОВ ================///|
	//===================================================////|

	// --- Читаем @query_content
	err := br.QueryRow().Scan(
		&content.ID, &content.TargetType, &content.AuthorID,
		&content.Title, &content.Description, &content.TextContent,
		&content.CountLikes, &content.CountComments,
		&content.CreatedAt,
		&content.IsAuthor,
		&content.AuthorAvatarURL,
		&content.AuthorLogin,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ParsingUserContent{}, domain.ErrNotFound
		}
		return model.ParsingUserContent{}, domain.ErrInternalServerError
	}

	// --- Читаем @query_files
	file_rows, err := br.Query()
	if err != nil {
		return model.ParsingUserContent{}, domain.ErrInternalServerError
	}
	defer file_rows.Close()

	for file_rows.Next() {
		var fileURL string

		err := file_rows.Scan(&fileURL)
		if err != nil {
			return model.ParsingUserContent{}, domain.ErrFailedToScanFilesUrl
		}

		content.FilesURLS = append(content.FilesURLS, fileURL)
	}
	if err = file_rows.Err(); err != nil {
		return model.ParsingUserContent{}, domain.ErrFailedToScanFilesUrl
	}

	// --- Читаем @query_tags
	tag_rows, err := br.Query()
	if err != nil {
		return model.ParsingUserContent{}, domain.ErrInternalServerError
	}
	defer tag_rows.Close()

	for tag_rows.Next() {
		var tag string

		err := tag_rows.Scan(&tag)
		if err != nil {
			return model.ParsingUserContent{}, domain.ErrFailedToScanHashTags
		}

		content.HashTags = append(content.HashTags, tag)
	}
	if err = tag_rows.Err(); err != nil {
		return model.ParsingUserContent{}, domain.ErrFailedToScanHashTags
	}

	return content, nil
}
