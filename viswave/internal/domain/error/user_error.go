package domain

import "net/http"

var (
	ErrInternalServerError      = AppError{Message: "internal server error. try again", StatusCode: http.StatusInternalServerError}
	ErrLoginOrEmailAlreadyInUse = AppError{Message: "current login or email already in use", StatusCode: http.StatusConflict}
	ErrIncorrectLoginData       = AppError{Message: "incorrect login information", StatusCode: http.StatusBadRequest}
	ErrFailedToScanFilesUrl     = AppError{Message: "failed to scan content file url", StatusCode: http.StatusInternalServerError}
	ErrFailedToScanFilesID      = AppError{Message: "failed to scan content file id", StatusCode: http.StatusInternalServerError}
	ErrFailedToScanHashTags     = AppError{Message: "failed to scan content hashtags", StatusCode: http.StatusInternalServerError}
	ErrFailedToScanComments     = AppError{Message: "failed to scan comments", StatusCode: http.StatusInternalServerError}
	ErrFailedToScanMessages     = AppError{Message: "failed to scan messages", StatusCode: http.StatusInternalServerError}
	ErrFailedToScanMessageFiles = AppError{Message: "failed to scan message files", StatusCode: http.StatusInternalServerError}
	ErrNotFound                 = AppError{Message: "not fount", StatusCode: http.StatusNotFound}
	ErrFailedToDeleteContent    = AppError{Message: "content not found or not access rights", StatusCode: http.StatusBadRequest}
	ErrFailedToUpdateContent    = AppError{Message: "content not found or not access rights", StatusCode: http.StatusBadRequest}
	ErrFailedToScanContent      = AppError{Message: "failed to scan content", StatusCode: http.StatusInternalServerError}
	ErrFailedLikeConflict       = AppError{Message: "like conflict", StatusCode: http.StatusConflict}
	ErrFailedChatConflic        = AppError{Message: "chat conflict", StatusCode: http.StatusConflict}
)
