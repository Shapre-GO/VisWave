package handler

import (
	"net/http"
	"viswaveru/internal/model"
	"viswaveru/internal/service"
	"viswaveru/internal/webutil"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ РЕГИСТРАЦИЯ НОВОГО ПОЛЬЗОВАТЕЛЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ГЛАВНАЯ ФУНКЦИЯ РЕГИСТРАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var input model.CreateUser

	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	user, token, err := h.userService.CreateUser(ctx, &input)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		MaxAge:   2592000,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	webutil.RespondWithJSON(w, http.StatusCreated, user)
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПРОВЕРКА ДОСТУПНОСТИ LIVE TIME ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

// Проверяет доступность почты в момент введения
func (h *UserHandler) CheckAccessEmail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var input struct {
		Email string `json:"email"`
	}
	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	if err := h.userService.CheckAccessEmail(ctx, input.Email); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}

// Проверяет доступность логина в момент введения (Запускать только после = 4х символов)
func (h *UserHandler) CheckAccessLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var input struct {
		Login string `json:"login"`
	}
	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	if err := h.userService.CheckAccessLogin(ctx, input.Login); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ АВТОРИЗАЦИЯ ПОЛЬЗОВАТЕЛЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var input model.LoginUser

	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	user, token, err := h.userService.Login(ctx, &input)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		MaxAge:   2592000,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	webutil.RespondWithJSON(w, http.StatusOK, user)
}
