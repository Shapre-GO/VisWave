package domain

import "net/http"

var (
	ErrInternalServerError = AppError{Message: "internal server error. try again", StatusCode: http.StatusInternalServerError}
	ErrFailedScan          = AppError{Message: "failed scan", StatusCode: http.StatusInternalServerError}
	ErrConflict            = AppError{Message: "conflict", StatusCode: http.StatusConflict}
	ErrNotFound            = AppError{Message: "not found", StatusCode: http.StatusNotFound}
	ErrNotAccess           = AppError{Message: "not access", StatusCode: http.StatusBadRequest}
)

var (
	ErrInvalidData           = AppError{Message: "invalid data", StatusCode: http.StatusBadRequest}
	ErrNotValidID            = AppError{Message: "not valid id", StatusCode: http.StatusBadRequest}
	ErrNotValidLogin         = AppError{Message: "invalid login", StatusCode: http.StatusBadRequest}
	ErrNotValidEmail         = AppError{Message: "invalid email", StatusCode: http.StatusBadRequest}
	ErrNotValidPassword      = AppError{Message: "invalid password", StatusCode: http.StatusBadRequest}
	ErrNotValidLastMessageID = AppError{Message: "not valid msg id", StatusCode: http.StatusBadRequest}
	ErrInvalidContent        = AppError{Message: "invalid content", StatusCode: http.StatusBadRequest}
	ErrInvalidOperationType  = AppError{Message: "invalid operation type", StatusCode: http.StatusInternalServerError}
)

var (
	ErrInvalidURL = AppError{Message: "invalid url", StatusCode: http.StatusBadRequest}
)

var (
	ErrInvalidContentType     = AppError{Message: "invalid content type", StatusCode: http.StatusBadRequest}
	ErrInvalidTitle           = AppError{Message: "title must be between 1 and 200 characters", StatusCode: http.StatusBadRequest}
	ErrBlogTextTooLong        = AppError{Message: "blog text content cannot exceed 1000 characters", StatusCode: http.StatusBadRequest}
	ErrInvalidPostTextLength  = AppError{Message: "post text content must be between 500 and 2000 characters", StatusCode: http.StatusBadRequest}
	ErrInvalidTopicTextLength = AppError{Message: "topic text content must be between 50 to 300 characters", StatusCode: http.StatusBadRequest}
	ErrInvalidPinDescription  = AppError{Message: "pin description must be between 10 and 300 characters", StatusCode: http.StatusBadRequest}
	ErrPinCannotHaveText      = AppError{Message: "pin cannot contain main text content, use description instead", StatusCode: http.StatusBadRequest}
	ErrTooManyHashtags        = AppError{Message: "you can add a maximum of 3 hashtags", StatusCode: http.StatusBadRequest}
	ErrInvalidHashtagLength   = AppError{Message: "each hashtag must be between 2 and 40 characters long", StatusCode: http.StatusBadRequest}
	ErrFailedToGetUrl         = AppError{Message: "failed to get url", StatusCode: http.StatusInternalServerError}
)
