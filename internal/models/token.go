package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenClaims struct {
	UserID int    `json:"sub"`   // Subject: ID пользователя
	Email  string `json:"email"` // Email пользователя
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// RefreshToken — модель для хранения refresh токенов в БД
type RefreshToken struct {
	ID        int        `db:"id"`
	UserID    int        `db:"user_id"`
	TokenHash string     `db:"token_hash"` // SHA-256 хеш токена
	ExpiresAt time.Time  `db:"expires_at"`
	CreatedAt time.Time  `db:"created_at"`
	RevokedAt *time.Time `db:"revoked_at"` // NULL если активен
}
