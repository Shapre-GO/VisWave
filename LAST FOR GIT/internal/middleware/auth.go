package middleware

import (
	"context"
	"errors"
	"net/http"
	"viswaveru/internal/redis_repo"
	"viswaveru/internal/webutil"

	"github.com/redis/go-redis/v9"
)

// Определяем уникальный тип для ключа контекста, чтобы избежать конфликтов с другими библиотеками
type contextKey string

const UserIDKey contextKey = "userID"

// AuthRequired закрывает доступ для неавторизованных пользователей
func AuthRequired(redisRepo *redis_repo.SessionRedis) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1. Достаем куку сессии
			cookie, err := r.Cookie("session_id")
			if err != nil {
				// Куки нет — отдаем 401 через твой webutil
				webutil.RespondWithError(w, errors.New("unauthorized: missing token"))
				return
			}

			// 2. Проверяем токен в Redis
			session, err := redisRepo.Get(r.Context(), cookie.Value)
			if err != nil {
				if errors.Is(err, redis.Nil) {
					// Сессия протухла в Redis
					webutil.RespondWithError(w, errors.New("unauthorized: session expired"))
					return
				}
				// Техническая ошибка кэша
				webutil.RespondWithError(w, errors.New("internal server error"))
				return
			}

			// 3. 🌟 Записываем UserID в контекст запроса r.Context()
			ctx := context.WithValue(r.Context(), UserIDKey, session.UserID)

			// Передаем измененный контекст дальше по цепочке в хендлеры
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
