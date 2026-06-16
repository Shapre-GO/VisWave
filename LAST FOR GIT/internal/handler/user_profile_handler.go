package handler

import (
	"errors"
	"net/http"
	"strconv"
	domain "viswaveru/domain/error"
	"viswaveru/internal/middleware"
	"viswaveru/internal/model"
	"viswaveru/internal/service"
	"viswaveru/internal/webutil"
)

type UserProfileHandler struct {
	profileService *service.UserProfileService
}

func NewUserProfileHandler(profileService *service.UserProfileService) *UserProfileHandler {
	return &UserProfileHandler{profileService: profileService}
}

func (h *UserProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	findProfileIDStr := r.PathValue("id")
	profileID, err := strconv.ParseInt(findProfileIDStr, 10, 64)
	if err != nil {
		webutil.RespondWithError(w, domain.ErrInvalidURL)
		return
	}

	prof, err := h.profileService.GetProfile(ctx, userID, profileID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, prof)
}

func (h *UserProfileHandler) UpdateProfileAvatar(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	file, header, err := webutil.ReadSingleWebPAvatar(w, r, "avatar")
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	prof, err := h.profileService.EditProfileFields(ctx, userID, nil, file, header)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, prof)
}

func (h *UserProfileHandler) UpdateProfileFields(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	var input model.EditProfileFields
	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	prof, err := h.profileService.EditProfileFields(ctx, userID, &input, nil, nil)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, prof)
}

func (h *UserProfileHandler) GetProfileContent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	// Берем и парсим
	profileIDStr := r.PathValue("profile_id")
	targetType := r.PathValue("target_type")

	profileID, err := strconv.ParseInt(profileIDStr, 10, 64)
	if err != nil {
		webutil.RespondWithError(w, domain.ErrNotValidID)
		return
	}
	// Парсим доп аргументы
	query := r.URL.Query()
	lastGet := int64(0)
	if lastStr := query.Get("last_id"); lastStr != "" {
		if parsedLast, err := strconv.ParseInt(lastStr, 10, 64); err != nil {
			lastGet = parsedLast
		}
	}
	// Заход в сервис
	contens, err := h.profileService.GetProfileContent(ctx, userID, profileID, targetType, lastGet)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, contens)
}
