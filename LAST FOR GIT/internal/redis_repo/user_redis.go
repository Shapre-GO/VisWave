package redis_repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type UserSession struct {
	UserID int64  `json:"user_id"`
	Login  string `json:"login"`
}

type SessionRedis struct {
	rdb *redis.Client
}

func NewSessionRedis(rdb *redis.Client) *SessionRedis {
	return &SessionRedis{rdb: rdb}
}

func (r *SessionRedis) Save(
	ctx context.Context,
	token string, session *UserSession, ttl time.Duration,
) error {
	jsonData, err := json.Marshal(session)
	if err != nil {
		return err
	}
	key := "session:" + token
	return r.rdb.Set(ctx, key, jsonData, ttl).Err()
}

func (r *SessionRedis) Get(
	ctx context.Context,
	token string,
) (*UserSession, error) {
	var session UserSession
	key := "session:" + token

	jsonData, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(jsonData), &session); err != nil {
		return nil, err
	}
	return &session, nil
}
