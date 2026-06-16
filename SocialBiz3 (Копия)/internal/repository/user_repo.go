package repository

import (
	"context"
	"errors"

	"socialbiz3/internal/db"
	"socialbiz3/internal/domain/debuger"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"

	"github.com/jackc/pgx/v5"
)

type UserRepo struct {
}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

// CreateUser - Создаёт нового пользователя в базе.
//
// Возвращает обратно модель GetUserDataForLogin:
//   - id
//   - login
//   - role
//   - avatar
func (r *UserRepo) CreateUser(ctx context.Context, params *model.ReqUserRegister) (model.GetUserDataForLogin, error) {
	var exists model.GetUserDataForLogin

	query := `WITH new_user AS(
		INSERT INTO users (email, password, login)
		VALUES ($1, $2, $3)
		RETURNING id, role, login
	), new_profile AS (
		INSERT INTO users_profile (user_id)
		SELECT id FROM new_user
		RETURNING user_id, avatar_url
	)
	SELECT nu.id, nu.login, nu.role, np.avatar_url
	FROM new_user nu
	JOIN new_profile np ON nu.id = np.user_id`

	err := db.Pool.QueryRow(ctx, query,
		params.Email, params.Password, params.Login).Scan(
		&exists.ID, &exists.Login, &exists.Role, &exists.AvatarUrl)
	if err != nil {
		debuger.PrintError(err, "(r *UserRepo) CreateUser")
		return model.GetUserDataForLogin{}, domain.ErrRepoCreateUser
	}
	return exists, nil
}

// ПРОВЕРКА ЗАНЯТОСТИ ДАННЫХ
func (r *UserRepo) IsLoginFree(ctx context.Context, login string) (bool, error) {
	var exists bool

	query := `SELECT 1 FROM users WHERE login = $1`

	err := db.Pool.QueryRow(ctx, query, login).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		debuger.PrintError(err, "(r *UserRepo) IsLoginFree")
		return false, domain.ErrRepoInternal
	}
	return false, nil
}

func (r *UserRepo) IsEmailFree(ctx context.Context, email string) (bool, error) {
	var exists bool

	query := "SELECT 1 FROM users WHERE email = $1"

	err := db.Pool.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		debuger.PrintError(err, "(r *UserRepo) IsEmailFree")
		return false, domain.ErrRepoInternal
	}
	return false, nil
}

// ---------------------------------

func (r *UserRepo) FindUser(ctx context.Context, params *model.ReqUserLogin) (model.GetUserDataForLogin, string, error) {
	var exists model.GetUserDataForLogin
	var hashed_pass string

	query := `SELECT u.id, u.password, u.login, u.role, COALESCE(up.avatar_url, '')
	          FROM users u
	          LEFT JOIN users_profile up ON u.id = up.user_id
	          WHERE u.email = $1`

	err := db.Pool.QueryRow(ctx, query, params.Email).Scan(
		&exists.ID, &hashed_pass, &exists.Login, &exists.Role, &exists.AvatarUrl)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			debuger.PrintError(err, "(r *UserRepo) FindUser")
			return model.GetUserDataForLogin{}, "", domain.ErrInvalidCredentials
		}
		debuger.PrintError(err, "(r *UserRepo) FindUser")
		return model.GetUserDataForLogin{}, "", domain.ErrRepoInternal
	}
	return exists, hashed_pass, nil
}

func (r *UserRepo) FindByID(ctx context.Context, userID int64) (model.GetUserDataForLogin, error) {
	var exists model.GetUserDataForLogin

	query := `SELECT u.id, u.login, u.role, COALESCE(up.avatar_url, '')
	          FROM users u
	          LEFT JOIN users_profile up ON u.id = up.user_id
	          WHERE u.id = $1`

	err := db.Pool.QueryRow(ctx, query, userID).Scan(
		&exists.ID, &exists.Login, &exists.Role, &exists.AvatarUrl)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			debuger.PrintError(err, "(r *UserRepo) FindByID")
			return model.GetUserDataForLogin{}, domain.ErrRepoNotFound
		}
		debuger.PrintError(err, "(r *UserRepo) FindByID")
		return model.GetUserDataForLogin{}, domain.ErrRepoInternal
	}
	return exists, nil
}
