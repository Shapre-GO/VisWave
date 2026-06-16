package repository

import (
	"context"
	"errors"
	domain "viswaveru/domain/error"
	"viswaveru/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct{ pool *pgxpool.Pool }

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) CreateUser(
	ctx context.Context,
	fields *model.CreateUser,
) (model.GetLoginedUser, error) {

	user := model.GetLoginedUser{
		AvatarURL: nil,
		Login:     fields.Login,
	}

	err := r.pool.QueryRow(ctx, `
		WITH create_user AS(
			INSERT INTO users(login, email, password)
			VALUES ($1, $2, $3)
			RETURNING id
		)
		INSERT INTO users_profile (user_id)
		SELECT create_user.id
		FROM create_user
		RETURNING user_id

	`, fields.Login, fields.Email, fields.Password).Scan(&user.ID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return user, domain.ErrConflict
		}
		return user, domain.ErrInternalServerError
	}
	return user, nil
}

// Проверка занят ли email или нет
func (r *UserRepo) FindEmail(
	ctx context.Context,
	email string,
) error {
	var exists bool

	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)
	`, email).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return domain.ErrInternalServerError
	}
	return domain.ErrConflict
}

// Проверка занят ли login или нет
func (r *UserRepo) FindLogin(
	ctx context.Context,
	login string,
) error {
	var exists bool

	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM users WHERE login = $1)
	`, login).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return domain.ErrInternalServerError
	}
	return domain.ErrConflict
}

// Авторизациия возвращает все нужные данные + пароль для сверки в сервисе
func (r *UserRepo) LoginUser(
	ctx context.Context,
	params *model.LoginUser,
) (model.GetLoginedUser, string, error) {

	user := model.GetLoginedUser{}
	var password string

	err := r.pool.QueryRow(ctx, `
		SELECT users.id, users.login, users.password, prof.avatar_url
		FROM users
		JOIN users_profile prof ON prof.user_id = users.id
		WHERE users.login = $1 OR users.email = $1
	`, params.LoginOrEmail).Scan(&user.ID, &user.Login, &user.AvatarURL, &password)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user, password, domain.ErrNotFound
		}
		return user, password, domain.ErrInternalServerError
	}
	return user, password, nil
}
