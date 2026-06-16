package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/repository"
)

type AuthService struct {
	userRepo     *repository.UserRepo
	tokenRepo    *repository.RefreshTokenRepo
	accessSecret []byte
}

func NewAuthService(userRepo *repository.UserRepo, tokenRepo *repository.RefreshTokenRepo, accessSecret string) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		accessSecret: []byte(accessSecret),
	}
}

// Register создаёт пользователя, хеширует пароль, выдаёт Access Token (json) и Refresh Token (httpOnly cookie)
func (s *AuthService) Register(ctx context.Context, params *model.ReqUserRegister) (model.GetUserDataForLogin, *http.Cookie, error) {
	if !validateEmail(params.Email) {
		return model.GetUserDataForLogin{}, nil, domain.ErrInvalidEmail
	}
	if !validatePassword(params.Password) {
		return model.GetUserDataForLogin{}, nil, domain.ErrInvalidPassword
	}

	loginFree, err := s.userRepo.IsLoginFree(ctx, params.Login)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}
	if !loginFree {
		return model.GetUserDataForLogin{}, nil, domain.ErrRepoLoginUsed
	}

	emailFree, err := s.userRepo.IsEmailFree(ctx, params.Email)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}
	if !emailFree {
		return model.GetUserDataForLogin{}, nil, domain.ErrRepoEmailUsed
	}

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(params.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}
	params.Password = string(hashedPass)

	userData, err := s.userRepo.CreateUser(ctx, params)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}

	return s.generateSession(userData.ID)
}

// Login проверяет учётные данные и выдаёт токены
func (s *AuthService) Login(ctx context.Context, params *model.ReqUserLogin) (model.GetUserDataForLogin, *http.Cookie, error) {
	if !validateEmail(params.Email) {
		return model.GetUserDataForLogin{}, nil, domain.ErrInvalidEmail
	}
	if params.Password == "" {
		return model.GetUserDataForLogin{}, nil, domain.ErrInvalidPassword
	}

	user, hashedPass, err := s.userRepo.FindUser(ctx, params)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hashedPass), []byte(params.Password)) != nil {
		return model.GetUserDataForLogin{}, nil, domain.ErrInvalidCredentials
	}
	return s.generateSession(user.ID)
}

// RefreshTokens проверяет Refresh Token, удаляет старый и выдаёт новую пару токенов
func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (model.GetUserDataForLogin, *http.Cookie, error) {
	tokenHash := hashToken(refreshToken)
	token, err := s.tokenRepo.FindRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, domain.ErrRepoNotFound) {
			return model.GetUserDataForLogin{}, nil, domain.ErrRefreshTokenInvalid
		}
		return model.GetUserDataForLogin{}, nil, err
	}
	if time.Now().After(token.ExpiresAt) {
		_ = s.tokenRepo.DeleteRefreshToken(ctx, tokenHash)
		return model.GetUserDataForLogin{}, nil, domain.ErrRefreshTokenExpired
	}

	// Ротация – удаляем использованный токен
	if err := s.tokenRepo.DeleteRefreshToken(ctx, tokenHash); err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}

	return s.generateSession(token.UserID)
}

// Logout удаляет Refresh Token из БД и возвращает пустую куку для очистки на клиенте
func (s *AuthService) Logout(ctx context.Context, refreshToken string) (*http.Cookie, error) {
	tokenHash := hashToken(refreshToken)
	_ = s.tokenRepo.DeleteRefreshToken(ctx, tokenHash)

	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	}
	return cookie, nil
}

// ─────────────────────────────────────────────
// Внутренние методы генерации сессии и токенов
// ─────────────────────────────────────────────

// generateSession создаёт пару токенов, сохраняет Refresh и формирует ответ
func (s *AuthService) generateSession(userID int64) (model.GetUserDataForLogin, *http.Cookie, error) {
	accessToken, err := s.generateAccessToken(userID)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, domain.ErrCreateAccessToken
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}

	tokenHash := hashToken(refreshToken)
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := s.tokenRepo.SaveRefreshToken(context.Background(), userID, tokenHash, "unknown", expiresAt); err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}

	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Expires:  expiresAt,
	}

	userData, err := s.userRepo.FindByID(context.Background(), userID)
	if err != nil {
		return model.GetUserDataForLogin{}, nil, err
	}

	// Заполняем токен в ответе
	userData.AccessToken = accessToken

	return userData, cookie, nil
}

// generateAccessToken создаёт JWT Access Token с полем user_id и сроком 15 минут
func (s *AuthService) generateAccessToken(userID int64) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": userID,
		"iat":     now.Unix(),
		"exp":     now.Add(15 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.accessSecret)
}

// ValidateAccessToken проверяет Access Token и возвращает userID
func (s *AuthService) ValidateAccessToken(tokenString string) (int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.ErrAccessTokenInvalid
		}
		return s.accessSecret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return 0, domain.ErrAccessTokenExpired
		}
		return 0, domain.ErrAccessTokenInvalid
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return 0, domain.ErrAccessTokenInvalid
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, domain.ErrAccessTokenInvalid
	}
	return int64(userIDFloat), nil
}

// ────────────────────────────────
// Вспомогательные чистые функции
// ────────────────────────────────

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// validateEmail проверяет формат email
func validateEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// validatePassword проверяет требования к паролю
func validatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	var hasUpper, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsDigit(char):
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{};':\"\\|,.<>/?~", char):
			hasSpecial = true
		}
	}

	return hasUpper && hasDigit && hasSpecial
}
