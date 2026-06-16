package handler

import (
	"context"
	"net/http"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
	"strings"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.ReqUserRegister
	if err := decodeJSONBody(w, r, 100, &req); err != nil {
		return
	}
	defer r.Body.Close()

	userData, cookie, err := h.authService.Register(ctx, &req)
	if err != nil {
		WriteError(w, err)
		return
	}

	http.SetCookie(w, cookie)
	WriteJSONResponse(w, http.StatusCreated, userData)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.ReqUserLogin
	if err := decodeJSONBody(w, r, 100, &req); err != nil {
		return
	}
	defer r.Body.Close()

	userData, cookie, err := h.authService.Login(ctx, &req)
	if err != nil {
		WriteError(w, err)
		return
	}

	http.SetCookie(w, cookie)
	WriteJSONResponse(w, http.StatusCreated, userData)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	clearCookie, err := h.authService.Logout(ctx, cookie.Value)
	if err != nil {
		WriteError(w, err)
		return
	}

	http.SetCookie(w, clearCookie)
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		WriteError(w, domain.ErrRefreshTokenInvalid)
		return
	}

	userData, newCookie, err := h.authService.RefreshTokens(ctx, cookie.Value)
	if err != nil {
		WriteError(w, err)
		return
	}

	http.SetCookie(w, newCookie)
	WriteJSONResponse(w, http.StatusOK, userData)
}

func (h *AuthHandler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			WriteError(w, domain.ErrAccessTokenInvalid)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			WriteError(w, domain.ErrAccessTokenInvalid)
			return
		}

		userID, err := h.authService.ValidateAccessToken(parts[1])
		if err != nil {
			WriteError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), "user_id", userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
