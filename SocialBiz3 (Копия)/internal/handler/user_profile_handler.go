package handler

import (
	"net/http"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
	"strconv"
)

type UserProfileHandler struct {
	userProfileService *service.UserProfileService
}

func NewUserProfileHandler(userProfileService *service.UserProfileService) *UserProfileHandler {
	return &UserProfileHandler{userProfileService: userProfileService}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET PROFILE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// =========================// ЗАГЛУШКА ДЛЯ РАЗРАБОТКИ //==========================//
// func (h *UserProfileHandler) Pass(w http.ResponseWriter, r *http.Request)

//==============// PRIVATE FUNC FOR HELPING GET PROFILE OPERATION //==============//

// Универсал который используется в функциях ниже для парса userID & lastContentID
func parseUserIdAndLastContentId(r *http.Request) (int64, int64, error) {
	// ===== // Парсим UserID // ===== //
	strUserID := r.PathValue("id")

	// 1 - Проверка целочисленности. Пользователя 0 не может существовать.
	userID, err := strconv.ParseInt(strUserID, 10, 64)
	if err != nil || userID == 0 {
		// WriteError(w, domain.ErrInvalidUrl)
		return 0, 0, domain.ErrInvalidUrl
	}

	// ===== // Парсим LastBlogID // ===== //
	// ---- ПАМЯТКА: r.URL.Query().Get("last_id") — достаёт last_id из строки запроса: ?last_id=15 → 15
	strContentID := r.URL.Query().Get("last_id")
	// 1 - Первый парам может быть пустым при первом обращении
	if strContentID == "" {
		return userID, 0, nil
	}
	// 2 - Проверка целочисленности
	lastContentID, err := strconv.ParseInt(strContentID, 10, 64)
	if err != nil {
		return 0, 0, domain.ErrInvalidUrl
	}

	return userID, lastContentID, nil
}

// =========================// PUBLIC FUNCS GET /profile //========================//
//
//	| >> MyProfile - для получения собственной карточки профиля
func (h *UserProfileHandler) MyProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := ctx.Value("user_id").(int64)

	profile, err := h.userProfileService.UserProfile(ctx, userID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, profile)
}

// =======================// PUBLIC FUNCS GET /profile/{id} //=====================//
//
//	| >> Profile - для получения карточки конретного пользователя профиля
func (h *UserProfileHandler) Profile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Достаём id из ссылки api/profile/id
	idStr := r.PathValue("id")
	// Преобразуем idStr строка для преобразования / 10 - система исчисления / 64 разрядность
	userID, err := strconv.ParseInt(idStr, 10, 64)
	// Если преобразование не удалось например не тот тип данных был
	if err != nil {
		WriteError(w, domain.ErrInvalidUserID)
		return
	}

	profile, err := h.userProfileService.UserProfile(ctx, userID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, profile)
}

// ===========// PUBLIC FUNCS GET /profile/{id}/blogs?last_id={@value} //==========//
//
//	| >> ProfileBlogs - для получения блогов конретного пользователя профиля
func (h *UserProfileHandler) ProfileBlogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, _ := ctx.Value("user_id").(int64)

	authorID, lastBlogID, err := parseUserIdAndLastContentId(r)
	if err != nil {
		WriteError(w, domain.ErrInvalidUrl)
		return
	}

	params := model.ReqGetProfileContent{
		UserID:    userID,
		AuthorID:  authorID,
		LastGetID: lastBlogID,
	}

	profileBlogs, err := h.userProfileService.GetUserProfileBlogs(ctx, &params)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, profileBlogs)
}

// ===========// PUBLIC FUNCS GET /profile/{id}/posts?last_id={@value} //==========//
//
//	| >> ProfilePosts - для получения блогов конретного пользователя профиля
func (h *UserProfileHandler) ProfilePosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, _ := ctx.Value("user_id").(int64)

	authorID, lastBlogID, err := parseUserIdAndLastContentId(r)
	if err != nil {
		WriteError(w, domain.ErrInvalidUrl)
		return
	}

	params := model.ReqGetProfileContent{
		UserID:    userID,
		AuthorID:  authorID,
		LastGetID: lastBlogID,
	}

	profilePosts, err := h.userProfileService.GetUserProfilePosts(ctx, &params)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, profilePosts)
}

// ==========// PUBLIC FUNCS GET /profile/{id}/topics?last_id={@value} //=========//
//
//	| >> ProfileTopics - для получения блогов конретного пользователя профиля
func (h *UserProfileHandler) ProfileTopics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, _ := ctx.Value("user_id").(int64)

	authorID, lastBlogID, err := parseUserIdAndLastContentId(r)
	if err != nil {
		WriteError(w, domain.ErrInvalidUrl)
		return
	}

	params := model.ReqGetProfileContent{
		UserID:    userID,
		AuthorID:  authorID,
		LastGetID: lastBlogID,
	}

	profileTopics, err := h.userProfileService.GetUserProfileTopics(ctx, &params)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, profileTopics)
}

// =======// PUBLIC FUNCS GET /profile/{id}/photo_posts?last_id={@value} //=======//
//
//	| >> ProfilePhotoPosts - для получения блогов конретного пользователя профиля
func (h *UserProfileHandler) ProfilePhotoPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, _ := ctx.Value("user_id").(int64)

	authorID, lastBlogID, err := parseUserIdAndLastContentId(r)
	if err != nil {
		WriteError(w, domain.ErrInvalidUrl)
		return
	}

	params := model.ReqGetProfileContent{
		UserID:    userID,
		AuthorID:  authorID,
		LastGetID: lastBlogID,
	}

	profilePhotoPosts, err := h.userProfileService.GetUserProfilePhotoPosts(ctx, &params)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, profilePhotoPosts)
}

// /‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ UPDATE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
// _______________________________________________________________________________________/
func (h *UserProfileHandler) UpdateProfileField(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := ctx.Value("user_id").(int64)

	var req model.ReqUpdateUserProfileField

	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	if err := h.userProfileService.UpdateProfileField(ctx, userID, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, map[string]string{"message": "profile updated"})
}

func (h *UserProfileHandler) UpdateAvatar(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := ctx.Value("user_id").(int64)

	file, header, _, err := parseMultipartForm(r, 600, true)
	if err != nil {
		WriteError(w, err)
		return
	}
	defer file.Close()

	if err := ValidateWebP(header, 300); err != nil {
		WriteError(w, err)
		return
	}
	// Проверяем что аватарка 1:1 и качество не больше 720p
	if err := ValidateImageAspectRatioAndWidth(header, 1, 1, 720); err != nil {
		WriteError(w, err)
		return
	}

	public_url, err := h.userProfileService.UpdateProfileAvatar(ctx, userID, file, header)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusOK, public_url)
}
