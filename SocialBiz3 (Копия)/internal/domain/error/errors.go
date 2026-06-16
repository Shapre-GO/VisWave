package domain

import "errors"

// ────────────────────────────
// Ошибки уровня репозитория
// ────────────────────────────

var (
	ErrRepoCreateUser       = errors.New("failed to create new user") // Добавлен в MapError как | StatusInternalServerError
	ErrRepoEmailUsed        = errors.New("email already taken")       // Добавлен в MapError как | StatusBadRequest
	ErrRepoLoginUsed        = errors.New("login already taken")       // Добавлен в MapError как | StatusBadRequest
	ErrRepoNotFound         = errors.New("entity not found")          // Добавлен в MapError как | StatusNotFound
	ErrRepoInternal         = errors.New("internal database error")   // Добавлен в MapError как | StatusInternalServerError
	ErrRepoFailedScan       = errors.New("failed scan")               // Добавлен в MapError как | StatusInternalServerError
	ErrRepoNoAccess         = errors.New("no access")
	ErrRepoDuplicate        = errors.New("attempt to create a duplicate") // Добавлен в MapError как | StatusBadRequest
	ErrRepoUserNotOrgMember = errors.New("user no organization member")   // Добавлен в MapError как | StatusBadRequest
)

// ────────────────────────────
// Ошибки уровня сервиса
// ────────────────────────────

var (
	// Валидация входных данных
	ErrInvalidEmail    = errors.New("invalid email format")                                                                             // Добавлен в MapError как | StatusBadRequest
	ErrInvalidPassword = errors.New("password must be at least 8 characters and contain uppercase letter, digit and special character") // Добавлен в MapError как | StatusBadRequest
	ErrInvalidUserID   = errors.New("invalid userid")                                                                                   // Добавлен в MapError как | StatusBadRequest

	ErrInvalidUrl  = errors.New("invalid url request") // Добавлен в MapError как | StatusBadRequest
	ErrInvalidJSON = errors.New("invalid json")        // Добавлен в MapError как | StatusBadRequest

	ErrInvalidField    = errors.New("a non-existent field")                  // Добавлен в MapError как | StatusBadRequest
	ErrInvalidUsername = errors.New("the name cannot exceed 100 characters") // Добавлен в MapError как | StatusBadRequest
	ErrInvalidBio      = errors.New("the bio cannot exceed 300 characters")  // Добавлен в MapError как | StatusBadRequest

	ErrInvalidContentType = errors.New("invalid content type")              // Добавлен в MapError как | StatusBadRequest
	ErrInvalidParams      = errors.New("invalid params")                    // Добавлен в MapError как | StatusBadRequest
	ErrNoRights           = errors.New("current user dont have this right") // Добавлен в MapError как | StatusBadRequest
	ErrDetectedEmptyParam = errors.New("fill all content params")           // Добавлен в MapError как | StatusBadRequest

	// Ошибки приватной service.checkStrLen
	ErrVoidStr  = errors.New("the str cannot be empty.")    // Добавлен в MapError как | StatusBadRequest
	ErrShortStr = errors.New("the str is too short")        // Добавлен в MapError как | StatusBadRequest
	ErrLongStr  = errors.New("the str is too long")         // Добавлен в MapError как | StatusBadRequest
	ErrSpamStr  = errors.New("detected spam, edit content") // Добавлен в MapError как | StatusBadRequest

	// Ошибки приватной checkCategory
	ErrVoidCategory    = errors.New("the category cannot be empty")               // Добавлен в MapError как | StatusBadRequest
	ErrTooManyCategory = errors.New("too many categories, max 3 active category") // Добавлен в MapError как | StatusBadRequest
	ErrShortCategory   = errors.New("the category is too short")                  // Добавлен в MapError как | StatusBadRequest
	ErrLongCategory    = errors.New("the category is too long")                   // Добавлен в MapError как | StatusBadRequest

	// checkAvailableAddUserParams (Org_Panel_service)
	ErrInvalidOrgID         = errors.New("invalid org_id")
	ErrIncorrectTargetType  = errors.New("current target is not correct")
	ErrInvalidTargetID      = errors.New("invalid target_id")
	ErrIncorrectOrgUserName = errors.New("current username is not correct")
	ErrIncorrectOrgUserID   = errors.New("current user_id is not correct")
	ErrIncorrectSetRole     = errors.New("current set role is not correct")
	ErrInvalidChannelID     = errors.New("invalid channel_id")
	ErrInvalidRoomID        = errors.New("invalid room_id")
	// Учетные данные
	ErrInvalidCredentials = errors.New("invalid email or password") // Добавлен в MapError как | StatusUnauthorized

	// Токены
	ErrAccessTokenInvalid  = errors.New("invalid access token")          // Добавлен в MapError как | StatusUnauthorized
	ErrAccessTokenExpired  = errors.New("access token expired")          // Добавлен в MapError как | StatusUnauthorized
	ErrRefreshTokenInvalid = errors.New("invalid refresh token")         // Добавлен в MapError как | StatusUnauthorized
	ErrRefreshTokenExpired = errors.New("refresh token expired")         // Добавлен в MapError как | StatusUnauthorized
	ErrCreateAccessToken   = errors.New("failed to create access token") // Добавлен в MapError как | StatusInternalServerError
)
