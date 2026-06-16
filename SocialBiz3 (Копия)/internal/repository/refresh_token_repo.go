package repository

import (
	"context"
	"errors"
	"time"

	"socialbiz3/internal/db"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/jackc/pgx/v5"
)

type RefreshTokenRepo struct{}

func NewRefreshTokenRepo() *RefreshTokenRepo {
	return &RefreshTokenRepo{}
}

func (r *RefreshTokenRepo) SaveRefreshToken(ctx context.Context, userID int64, tokenHash, deviceInfo string, expiresAt time.Time) error {
	_, err := db.Pool.Exec(ctx,
		"INSERT INTO refresh_tokens (user_id, token_hash, device_info, expires_at) VALUES ($1, $2, $3, $4)",
		userID, tokenHash, deviceInfo, expiresAt)
	return err
}

func (r *RefreshTokenRepo) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	token := &model.RefreshToken{}
	err := db.Pool.QueryRow(ctx,
		"SELECT id, user_id, token_hash, device_info, created_at, expires_at FROM refresh_tokens WHERE token_hash = $1",
		tokenHash).Scan(&token.ID, &token.UserID, &token.TokenHash, &token.DeviceInfo, &token.CreatedAt, &token.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrRepoNotFound
		}
		return nil, domain.ErrRepoInternal
	}
	return token, nil
}

func (r *RefreshTokenRepo) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := db.Pool.Exec(ctx, "DELETE FROM refresh_tokens WHERE token_hash = $1", tokenHash)
	return err
}

func (r *RefreshTokenRepo) DeleteAllUserTokens(ctx context.Context, userID int64) error {
	_, err := db.Pool.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", userID)
	return err
}
