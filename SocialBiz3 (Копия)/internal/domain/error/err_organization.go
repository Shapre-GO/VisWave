package domain

import "net/http"

// Уровень хендлера
var (
	// organization_panel_handler.go
	ErrNotCorrectUserID        = AppError{Message: "not correct userID", StatusCode: http.StatusBadRequest}
	ErrNotCorrectOrgID         = AppError{Message: "not correct orgID", StatusCode: http.StatusBadRequest}
	ErrNotCorrectStructureID   = AppError{Message: "not correct structureID", StatusCode: http.StatusBadRequest}
	ErrNotCorrectStructureName = AppError{Message: "not correct structure name", StatusCode: http.StatusBadRequest}
	ErrNotCorrectSectionName   = AppError{Message: "not correct section name", StatusCode: http.StatusBadRequest}
	ErrNotCorrectTargetType    = AppError{Message: "not correct target type", StatusCode: http.StatusBadRequest}
	ErrNotCorrectOrgName       = AppError{Message: "not correct orgName", StatusCode: http.StatusBadRequest}
	ErrNotAccessRights         = AppError{Message: "not access right for this action", StatusCode: http.StatusBadRequest}
	ErrNotCorrectLastMessageID = AppError{Message: "not correct last message id", StatusCode: http.StatusBadRequest}
)

var (
	ErrInternalServer  = AppError{Message: "internal server error", StatusCode: http.StatusInternalServerError}
	ErrFailedScan      = AppError{Message: "failed to scan", StatusCode: http.StatusInternalServerError}
	ErrConflictOrgName = AppError{Message: "current org_name already used", StatusCode: http.StatusBadRequest}
)
