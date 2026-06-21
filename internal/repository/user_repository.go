package repository

import (
	"context"
	"database/sql"
	"fmt"
	"security-jwt/internal/models"
	"time"

	"github.com/lib/pq"
)

type UserRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, ID int) (*models.User, error)
	UpdatePassword(ctx context.Context, userID int, newPasswordHash string) error
	DeleteUser(ctx context.Context, userID int) error
	SaveRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

type UserRepositoryPostgres struct {
	db *sql.DB
}

func NewUserRepositoryPostgres(db *sql.DB) UserRepository {
	return &UserRepositoryPostgres{db: db}
}

func (r *UserRepositoryPostgres) CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error) {
	query := `INSERT INTO users(email, password_hash, created_at, updated_at) 
	VALUES ($1, $2, NOW(), NOW())
	RETURNING id, created_at, updated_at`

	user := &models.User{
		Email:        email,
		PasswordHash: passwordHash,
	}

	err := r.db.QueryRowContext(ctx, query, email, passwordHash).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return nil, fmt.Errorf("пользователь с таким email уже существует")
		}
		return nil, fmt.Errorf("ошибка создания пользователя: %w", err)
	}

	return user, nil
}

func (r *UserRepositoryPostgres) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {

	query := `SELECT id, email, password_hash, created_at, updated_at
	FROM users
	WHERE email = $1`

	user := &models.User{}

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("пользователь не найден")
		}
		return nil, fmt.Errorf("ошибка при поиске пользователя: %w", err)
	}

	return user, nil
}

func (r *UserRepositoryPostgres) GetUserByID(ctx context.Context, ID int) (*models.User, error) {

	query := `SELECT id, email, password_hash, created_at, updated_at
	FROM users
	WHERE id = $1`

	user := &models.User{}

	err := r.db.QueryRowContext(ctx, query, ID).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("пользователь не найден")
		}
		return nil, fmt.Errorf("ошибка при поиске пользователя: %w", err)
	}

	return user, nil
}

func (r *UserRepositoryPostgres) UpdatePassword(ctx context.Context, userID int, newPasswordHash string) error {
	if userID <= 0 {
		return fmt.Errorf("ID должен быть больше нуля")
	}
	if newPasswordHash == "" {
		return fmt.Errorf("newPasswordHash не должен быть пустым")
	}

	query := `UPDATE users SET password_hash = $1 WHERE id = $2`

	_, err := r.db.ExecContext(ctx, query, newPasswordHash, userID)
	if err != nil {
		return fmt.Errorf("ошибка во время смены пароля: %w", err)
	}

	return nil
}

func (r *UserRepositoryPostgres) DeleteUser(ctx context.Context, userID int) error {
	if userID <= 0 {
		return fmt.Errorf("ID должен быть больше нуля")
	}

	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("ошибка во время удаления пользователя: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения удалённых юзеров: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("юзер не найден")
	}

	return nil
}

func (r *UserRepositoryPostgres) SaveRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token_hash, expires_at, created_at)
	VALUES ($1, $2, $3, NOW())`

	_, err := r.db.ExecContext(ctx, query, userID, tokenHash, expiresAt)
	if err != nil {
		return fmt.Errorf("ошибка добавления Refresh Token'a в БД: %w", err)
	}

	return nil
}

func (r *UserRepositoryPostgres) GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	var token models.RefreshToken

	query := `SELECT id, user_id, token_hash, expires_at, created_at, revoked_at
	FROM refresh_tokens
	WHERE token_hash = $1`

	err := r.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.CreatedAt,
		&token.RevokedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("refresh token не найден")
		}
		return nil, fmt.Errorf("ошибка получения Refresh Token'a из БД: %w", err)
	}

	// if token.RevokedAt

	return &token, nil
}

func (r *UserRepositoryPostgres) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	query := `UPDATE refresh_tokens SET revoked_at = NOW() WHERE token_hash = $1`

	result, err := r.db.ExecContext(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("ошибка отмены Refresh Token'a в БД: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества обновленных строк: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("токен не найден")
	}

	return nil
}
