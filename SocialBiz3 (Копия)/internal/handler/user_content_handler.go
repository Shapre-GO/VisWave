package handler

import (
	"encoding/json"
	"net/http"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
)

type UserContentHandler struct {
	serviceUserContent *service.UserContentService
}

func NewUserContentHandler(serviceUserContent *service.UserContentService) *UserContentHandler {
	return &UserContentHandler{
		serviceUserContent: serviceUserContent,
	}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET PROFILE METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// =========================// ЗАГЛУШКА ДЛЯ РАЗРАБОТКИ //==========================//
// func (h *UserContentHandler) Pass(w http.ResponseWriter, r *http.Request)

// ========================= // ======================= //==========================//
// =====================// PUBLIC FUNCS POST /content/blog //======================//
//
//	| >> CreateBlog - для создания блога конретного пользователя профиля
func (h *UserContentHandler) CreateBlog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// --- Получаем айди пользователя
	userID := ctx.Value("user_id").(int64)
	// --- Парсим
	file, header, fields, err := parseMultipartForm(r, 300, false)
	if err != nil {
		WriteError(w, err)
		return
	}

	// === Если файла есть
	if file != nil {
		defer file.Close()
		// --- Делаем валидация изображения (WebP ONLY)
		if err = ValidateWebP(header, 250); err != nil {
			WriteError(w, err)
			return
		}
		// --- Делаем валидацию соотношения
		if err := ValidateImageDimensions(header, 64, 1080, 16, 5, 16, 30); err != nil {
			WriteError(w, err)
			return
		}
	}

	// --- Парсим всё в модель
	req := model.UserBlog{
		AuthorID: userID,
		ImageUrl: "",
		Title:    fields["title"],
		Content:  fields["content"],
	}

	// --- Передаём в сервис
	if err := h.serviceUserContent.CreateUserBlog(ctx, &req, &file, header); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success create new blog"})
}

// ========================= // ======================= //==========================//
// ======================// PUBLIC FUNCS POST /content/post //======================//
//
//	| >> CreatePost - для создания поста конретного пользователя профиля
func (h *UserContentHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// --- Получаем айди пользователя
	userID := ctx.Value("user_id").(int64)
	// --- Парсим
	file, header, fields, err := parseMultipartForm(r, 300, true)
	if err != nil {
		WriteError(w, err)
		return
	}

	defer file.Close()
	// --- Делаем валидация изображения (WebP ONLY)
	if err := ValidateWebP(header, 250); err != nil {
		WriteError(w, err)
		return
	}
	// --- Делаем валидацию соотношения сторон и качества изображения
	if err := ValidateImageAspectRatioAndWidth(header, 16, 5, 720); err != nil {
		WriteError(w, err)
		return
	}

	// --- Парсим категории в массив
	categoryStr := fields["category"]
	var categories []string
	if categoryStr != "" {
		if err := json.Unmarshal([]byte(categoryStr), &categories); err != nil {
			WriteError(w, domain.ErrInvalidJSON)
			return
		}
	}

	// --- Парсим всё в модель
	req := model.UserPost{
		AuthorID:  userID,
		ImageUrl:  "",
		Title:     fields["title"],
		Content:   fields["content"],
		ShortDesc: fields["short_desc"],
		Category:  categories,
	}

	// --- Передаём в сервис
	if err := h.serviceUserContent.CreateUserPost(ctx, &req, file, header); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success create new post"})
}

// ========================= // ======================= //==========================//
// =====================// PUBLIC FUNCS POST /content/topic //======================//
//
//	| >> CreateTopic - для создания топика конретного пользователя профиля
func (h *UserContentHandler) CreateTopic(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// --- Получаем айди пользователя
	userID := ctx.Value("user_id").(int64)

	var req model.UserTopic
	// --- Парсим
	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	// --- Передаём в сервис
	if err := h.serviceUserContent.CreateUserTopic(ctx, userID, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success create new post"})
}

// ========================= // ======================= //==========================//
// ==================// PUBLIC FUNCS POST /content/photo_post //====================//
//
//	| >> CreatePhotoPost - для создания фото поста конретного пользователя профиля
func (h *UserContentHandler) CreatePhotoPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// --- Получаем айди пользователя
	userID := ctx.Value("user_id").(int64)
	// --- Парсим
	file, header, fields, err := parseMultipartForm(r, 1100, true)
	if err != nil {
		WriteError(w, err)
		return
	}

	defer file.Close()
	// --- Делаем валидация изображения (WebP ONLY)
	if err := ValidateWebP(header, 1000); err != nil {
		WriteError(w, err)
		return
	}
	// --- Делаем валидацию соотношения сторон и качества изображения
	if err := ValidateImageDimensions(header, 300, 1080, 16, 5, 16, 30); err != nil {
		WriteError(w, err)
		return
	}

	// --- Парсим категории в массив
	categoryStr := fields["category"]
	var categories []string
	if categoryStr != "" {
		if err := json.Unmarshal([]byte(categoryStr), &categories); err != nil {
			WriteError(w, domain.ErrInvalidJSON)
			return
		}
	}

	// --- Парсим всё в модель
	req := model.UserPhotoPost{
		AuthorID:  userID,
		ImageUrl:  "",
		Title:     fields["title"],
		ShortDesc: fields["short_desc"],
		Category:  categories,
	}

	// --- Передаём в сервис
	if err := h.serviceUserContent.CreateUserPhotoPost(ctx, &req, file, header); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success create new post"})
}
