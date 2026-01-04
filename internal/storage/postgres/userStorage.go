package postgres

import (
	"context"
	"database/sql"
	"errors"
	"eventBooker/internal/service/interfaces"
	"eventBooker/internal/storage/entity"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) interfaces.UserRepository {
	return &UserRepository{db: db}
}

// CreateUser - создать пользователя.
func (u UserRepository) CreateUser(ctx context.Context, user *entity.User) (uuid.UUID, error) {
	exec := executorFromCtx(ctx, u.db)

	query := `INSERT INTO wb.users (email, name, telegram_id) VALUES ($1, $2, $3) RETURNING id`
	err := exec.QueryRowContext(ctx, query, user.Email, user.Name, user.TelegramID).Scan(&user.ID)
	if err != nil {
		return uuid.Nil, err
	}

	return user.ID, nil
}

// GetUserByID - получить пользователя по id.
func (u UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	query := `SELECT id, email, name, telegram_id, created_at FROM wb.users WHERE id = $1`

	var user entity.User
	err := u.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Email, &user.Name, &user.TelegramID, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail - получить пользователя по email.
func (u UserRepository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, email, name, telegram_id, created_at FROM wb.users WHERE email = $1`

	var user entity.User
	err := u.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.Name, &user.TelegramID, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByTelegramID - получить пользователя по telegram id.
func (u UserRepository) GetUserByTelegramID(ctx context.Context, telegramID string) (*entity.User, error) {
	query := `SELECT id, email, name, telegram_id, created_at FROM wb.users WHERE telegram_id = $1`

	var user entity.User
	err := u.db.QueryRowContext(ctx, query, telegramID).Scan(&user.ID, &user.Email, &user.Name, &user.TelegramID, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrUserNotFound
		}
		return nil, entity.ErrDatabaseError
	}
	return &user, nil
}
