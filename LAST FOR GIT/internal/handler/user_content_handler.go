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

type UserContentHandler struct {
	profileService *service.UserContentService
}

func NewUserContentHandler(profileService *service.UserContentService) *UserContentHandler {
	return &UserContentHandler{profileService: profileService}
}

func (h *UserContentHandler) CreateContent(w http.ResponseWriter, r *http.Request) {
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
	if file != nil {
		defer file.Close()
	}
	// Собираем текстовые поля
	var descPtr *string
	if desc := r.FormValue("description"); desc != "" {
		descPtr = &desc
	}
	var textPtr *string
	if text := r.FormValue("text_content"); text != "" {
		textPtr = &text
	}
	hashtags := r.PostForm["hashtags"]

	input := model.CreateUserContent{
		TargetType:  r.FormValue("target_type"),
		Title:       r.FormValue("title"),
		Description: descPtr,
		TextContent: textPtr,
		HashTags:    hashtags,
		FilesURL:    []string{},
	}
	// Передаём в сервис
	content, err := h.profileService.CreateContent(ctx, userID, &input, file, header)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusCreated, content)
}

func (h *UserContentHandler) EditContent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	var input model.UpdateUserContent
	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	content, err := h.profileService.EditContent(ctx, userID, &input)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, content)
}

// Удаляемый объект в url
func (h *UserContentHandler) DeleteContent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	contentIDStr := r.PathValue("id") // или chi.URLParam(r, "id")
	contentID, err := strconv.ParseInt(contentIDStr, 10, 64)
	if err != nil {
		webutil.RespondWithError(w, domain.ErrNotValidID) // 400 Bad Request
		return
	}

	id, err := h.profileService.DeleteContent(ctx, userID, contentID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, map[string]int64{"deleted_id": *id})
}
