package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"viswaveru/internal/db"
	"viswaveru/internal/handler"
	"viswaveru/internal/middleware"
	"viswaveru/internal/redis_repo"
	"viswaveru/internal/repository"
	"viswaveru/internal/service"

	"github.com/redis/go-redis/v9"
)

func main() {
	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ INITIALIZATE ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/
	ctx := context.Background()

	//  | >> db.InitDB() - подключаемся к PostgreSQL
	db.InitDB()
	defer db.CloseDB()

	//  | >> rdb - подключаемся к Redis для сессий
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // нет пароля по умолчанию
		DB:       0,  // стандартная БД
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis: ❌ Failed to connect: %v", err)
	}
	log.Println("redis: ✅ success connect to redis")

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ REPOSITORY ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	//  | >> Инициализация репозиториев (Передаем пулы баз данных)
	userRepo := repository.NewUserRepo()         // Передаем пул в Postgres репо
	redisRepo := redis_repo.NewSessionRedis(rdb) // Наш новый репозиторий сессий Redis

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ SERVICES ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	//  | >> Инициализация сервисов (Связываем Postgres и Redis репозитории)
	userService := service.NewUserService(userRepo, redisRepo)

	//  | >> Инициализация хендлеров
	userHandler := handler.NewUserHandler(userService)

	//  | >> Инициализация маршрутов и мидлварей
	mux := http.NewServeMux()
	authRequired := middleware.AuthRequired(redisRepo) // Создаем обертку авторизации

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ROUTES ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	// ===== Публичные эндпоинты (без middleware) =====
	mux.HandleFunc("POST /api/register", userHandler.Register)
	mux.HandleFunc("POST /api/login", userHandler.Login)
	mux.HandleFunc("POST /api/check-email", userHandler.CheckAccessEmail)

	// ===== 🔒 Защищенные эндпоинты (Оборачиваем через authRequired) =====
	// Передаем хендлер как http.HandlerFunc внутрь мидлвари. Теперь ошибка "not used" пропадет!
	// Пример:
	// mux.Handle("GET /api/chats", authRequired(http.HandlerFunc(chatHandler.GetMyChats)))

	//  | >> Настройка параметров и запуск сервака
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("🚀 Сервер успешно запущен на http://localhost%s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
