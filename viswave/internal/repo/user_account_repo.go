package repo

import (
	"context"
	"errors"
	"visvawe/internal/db"
	domain "visvawe/internal/domain/error"
	"visvawe/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type UserAccountRepo struct{}

func NewUserAccountRepo() *UserAccountRepo {
	return &UserAccountRepo{}
}

func (r *UserAccountRepo) CreateUser(ctx context.Context,
	params *model.UserCreate,
) (model.GetUser, error) {

	newUser := model.GetUser{}

	err := db.Pool.QueryRow(ctx, `
		WITH create_account AS(
			INSERT INTO users (login, email, password)
			VALUES $1, $2, $3
			RETURNING id, login, email, created_at
		),
		create_profile AS(
			INSERT INTO users_profile (user_id)
			SELECT create_account.id
			FROM create_account
			RETURNING user_id, avatar_id
		)
		SELECT 
			ca.id, ca.login, ca.email, ca.created_at,
			fp.avatar_url
		FROM create_account ca

		JOIN create_profile cp ON cp.user_id = ca.id
		-- Тут и так понятно что пустота, но возможно что потом измениться что-то
		LEFT JOIN public_files pf ON pf.id = cp.avatar_id
		
	`,
		params.Login,
		params.Email,
		params.Password).Scan(
		&newUser.ID,
		&newUser.Login,
		&newUser.Email,
		&newUser.CreatedAt,
		&newUser.AvatarURL,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.GetUser{}, domain.ErrLoginOrEmailAlreadyInUse
		}
		return model.GetUser{}, domain.ErrInternalServerError
	}

	return newUser, nil
}

func (r *UserAccountRepo) FindAccountForLogin(
	ctx context.Context,
	params *model.UserLogin,
) (model.GetUser, error) {
	userData := model.GetUser{}

	err := db.Pool.QueryRow(ctx, `
		SELECT u.id, u.login, u.email, u.password, u.created_at, up.avatar_url
		FROM users u
		JOIN users_profile up ON up.user_id = u.id
		WHERE login = $1

		UNION -- Просто схлопываем строчки

		SELECT u.id, u.login, u.email, u.password, u.created_at, up.avatar_url
		FROM users u
		JOIN users_profile up ON up.user_id = u.id
		WHERE email = $1
		
	`, params.LoginOrEmail).Scan(
		&userData.ID,
		&userData.Login,
		&userData.Email,
		&userData.Password,
		&userData.CreatedAt,
		&userData.AvatarURL,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.GetUser{}, domain.ErrIncorrectLoginData
		}
		return model.GetUser{}, domain.ErrInternalServerError
	}
	return userData, nil
}
