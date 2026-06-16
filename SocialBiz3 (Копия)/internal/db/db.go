// internal/db/db.go
package db

// sudo -u postgres psql -c "CREATE DATABASE socialbiz;"
// sudo -u postgres psql -c "CREATE USER socialbiz_admin WITH PASSWORD '19922004';"
// sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE socialbiz TO socialbiz_admin;"
// sudo -u postgres psql -d socialbiz -c "GRANT ALL ON SCHEMA public TO socialbiz_admin;"

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

// Инициализация и подключение к БД
func InitDB() {
	connStr := "user=socialbiz_admin password=19922004 dbname=socialbiz sslmode=disable host=localhost port=5432"

	// Парсинг конфига
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Panicf("db: Failed to config parse: %v", err)
	}

	//_______НАСТРОЙКА КОНФИГА PGXPOOL______
	config.MaxConns = 10                      // Максимальное кол-во соединений в пуле
	config.MinConns = 2                       // Минимальнок кол-во соединений в пуле. (Даже в простое будет как минимум 2 открытых соединения)
	config.MaxConnLifetime = 30 * time.Hour   // Время жизни соединения в целом. После будет открыто новое для избежания утечек памяти
	config.MaxConnIdleTime = 30 * time.Minute // Время простоя одного соединения до закрытия
	config.HealthCheckPeriod = time.Minute    // Время через которое проверяем состояние каждого соединения
	//_____________________________________/

	//_____________ДЕЙСТВИЯ С БД____________
	ctx := context.Background()

	// Открытие нового пула
	var poolErr error
	Pool, poolErr = pgxpool.NewWithConfig(ctx, config)
	if poolErr != nil {
		log.Panicf("db: Failed to create new pool: %v", poolErr)
	}

	// Проверка доступности БД
	if err = Pool.Ping(ctx); err != nil {
		log.Panicf("db: Failed to ping db: %v", err)
	}

	log.Println("db: ✅ success connect to db")
	//_____________________________________/
}

// Закрытие соединения с БД, в случае дропа софта
func CloseDB() {
	if Pool != nil {
		Pool.Close()
		log.Println("db: ✅ success closed db connection")
	}
}
