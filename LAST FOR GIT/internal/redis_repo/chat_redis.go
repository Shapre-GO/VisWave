package redis_repo

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type CompactChatCache struct {
	rdb *redis.Client
}

func NewCompactChatCache(rdb *redis.Client) *CompactChatCache {
	return &CompactChatCache{rdb: rdb}
}

// GrantLevel кэширует уровень прав юзера в чате (передаем цифру 1, 2, 3 или 4)
func (r *CompactChatCache) GrantLevel(ctx context.Context, userID, chatID int64, level int) error {
	key := fmt.Sprintf("user:chats:%d", userID)
	field := fmt.Sprintf("chat_%d", chatID)

	// Записываем цифру уровня прав
	err := r.rdb.HSet(ctx, key, field, level).Err()
	if err != nil {
		return err
	}

	return r.rdb.Expire(ctx, key, 24*time.Hour).Err()
}

// GetUserLevel возвращает цифру прав. Если кэша нет — вернет -1 (нужно проверить в PG)
func (r *CompactChatCache) GetUserLevel(ctx context.Context, userID, chatID int64) (int, error) {
	key := fmt.Sprintf("user:chats:%d", userID)
	field := fmt.Sprintf("chat_%d", chatID)

	val, err := r.rdb.HGet(ctx, key, field).Result()
	if err != nil {
		if err == redis.Nil {
			return -1, nil // Кэша нет
		}
		return 0, err
	}

	// Переводим строку из Redis в число Go
	level, _ := strconv.Atoi(val)
	return level, nil
}
