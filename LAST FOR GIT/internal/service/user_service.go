package service

import (
	"context"
	"time"
	domain "viswaveru/domain/error"
	"viswaveru/internal/helpers"
	"viswaveru/internal/model"
	"viswaveru/internal/redis_repo" // Твой пакет с redis_repo (структура UserSession и SessionRedis)
	"viswaveru/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo      *repository.UserRepo
	redisRepo *redis_repo.SessionRedis // 🌟 Добавили репозиторий Redis в структуру
}

// NewUserService принимает оба репозитория для сборки сервиса в main.go
func NewUserService(repo *repository.UserRepo, redisRepo *redis_repo.SessionRedis) *UserService {
	return &UserService{
		repo:      repo,
		redisRepo: redisRepo,
	}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ РЕГИСТРАЦИЯ НОВОГО ПОЛЬЗОВАТЕЛЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ГЛАВНАЯ ФУНКЦИЯ РЕГИСТРАЦИИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

// CreateUser регистрирует пользователя в Postgres и сразу открывает сессию в Redis на 30 дней
func (s *UserService) CreateUser(
	ctx context.Context,
	fields *model.CreateUser,
) (*model.GetLoginedUser, string, error) {

	// 1 Валидация + Получения хеша пароля
	hashedPassword, err := validateRegisterAndGetHashPassword(fields)
	if err != nil {
		return nil, "", err
	}
	fields.Password = hashedPassword
	// 2 - Обращение в БД
	user, err := s.repo.CreateUser(ctx, fields)
	if err != nil {
		return nil, "", err
	}
	// 3 - Создание сессии в Redis (Авторизация)
	sessionToken := uuid.New().String()

	sessionData := &redis_repo.UserSession{
		UserID: user.ID,
		Login:  user.Login,
	}
	// Вызываем Save из репозитория Redis. Задаем TTL сессии на 30 дней.
	_ = s.redisRepo.Save(ctx, sessionToken, sessionData, 30*24*time.Hour)

	return &user, sessionToken, nil
}

func validateRegisterAndGetHashPassword(fields *model.CreateUser) (string, error) {
	// 1 - Валидация логина
	if valid := helpers.IsValidLength(fields.Login, 4, 60); !valid {
		return "", domain.ErrNotValidLogin
	}
	// 2 - Валидация почты
	if valid := helpers.IsValidEmail(fields.Email); !valid {
		return "", domain.ErrNotValidEmail
	}
	// 3 - Валидация пароля
	if valid := helpers.IsValidLength(fields.Password, 8, 140); !valid {
		return "", domain.ErrNotValidPassword
	}
	// 4 - Генерация хеша пароля
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(fields.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", domain.ErrInternalServerError
	}
	return string(hashedPassword), nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ПРОВЕРКА ДОСТУПНОСТИ LIVE TIME ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________/

// Проверяет доступность почты в момент введения
func (s *UserService) CheckAccessEmail(ctx context.Context, email string) error {
	if valid := helpers.IsValidEmail(email); !valid {
		return domain.ErrNotValidEmail
	}
	if err := s.repo.FindEmail(ctx, email); err != nil {
		return err
	}
	return nil
}

// Проверяет доступность логина в момент введения (Запускать только после = 4х символов)
func (s *UserService) CheckAccessLogin(ctx context.Context, login string) error {
	if valid := helpers.IsValidLength(login, 4, 60); !valid {
		return domain.ErrNotValidLogin
	}
	if err := s.repo.FindLogin(ctx, login); err != nil {
		return err
	}
	return nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ АВТОРИЗАЦИЯ ПОЛЬЗОВАТЕЛЯ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func (s *UserService) Login(ctx context.Context,
	fields *model.LoginUser,
) (*model.GetLoginedUser, string, error) {

	// 1 - Валидация логина-почты
	if fields.LoginOrEmail == "" {
		return nil, "", domain.ErrInvalidData
	}
	// 2 - Валидация пароля
	if valid := helpers.IsValidLength(fields.Password, 8, 140); !valid {
		return nil, "", domain.ErrInvalidData
	}
	// 3 - Обращение в БД для получения данных
	user, password, err := s.repo.LoginUser(ctx, fields)
	if err != nil {
		return nil, "", err
	}
	// 4 - Сверка переданного и сохраннёного пароля
	err = bcrypt.CompareHashAndPassword([]byte(password), []byte(fields.Password))
	if err != nil {
		return nil, "", domain.ErrInvalidData
	}
	sessionToken := uuid.New().String()
	sessionData := &redis_repo.UserSession{
		UserID: user.ID,
		Login:  user.Login,
	}
	err = s.redisRepo.Save(ctx, sessionToken, sessionData, 30*24*time.Hour)
	if err != nil {
		return nil, "", domain.ErrInternalServerError
	}
	return &user, sessionToken, nil
}
