package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"security-jwt/internal/models"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager interface {
	GenerateTokens(user *models.User) (*models.TokenPair, string, error)
	ValidateToken(tokenString string) (*models.TokenClaims, error)
	GenerateAccessToken(user *models.User) (string, error)
	GetRefreshTTL() time.Duration
}

type jwtManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewJWTManager(secret string) (*jwtManager, error) {
	if secret == "" {
		return nil, errors.New("JWT_SECRET environment variable is required")
	}

	if len(secret) < 32 {
		return nil, errors.New("weak secret: minimum 32 characters required")
	}

	accessTTL := 15 * time.Minute
	if env := os.Getenv("JWT_ACCESS_EXPIRE"); env != "" {
		parsed, err := time.ParseDuration(env)
		if err != nil {
			return nil, fmt.Errorf("invalid JWT_ACCESS_EXPIRE format: %w", err)
		}
		if parsed > 15*time.Minute {
			return nil, errors.New("JWT_ACCESS_EXPIRE cannot exceed 15 minutes")
		}
		if parsed <= 0 {
			return nil, errors.New("JWT_ACCESS_EXPIRE must be positive")
		}
		accessTTL = parsed
	}

	refreshTTL := 7 * 24 * time.Hour
	if env := os.Getenv("JWT_REFRESH_EXPIRE"); env != "" {
		parsed, err := time.ParseDuration(env)
		if err != nil {
			return nil, fmt.Errorf("invalid JWT_REFRESH_EXPIRE format: %w", err)
		}

		if parsed > 7*24*time.Hour {
			return nil, errors.New("JWT_REFRESH_EXPIRE cannot exceed 7 days")
		}
		if parsed <= 0 {
			return nil, errors.New("JWT_REFRESH_EXPIRE must be positive")
		}
		refreshTTL = parsed
	}

	return &jwtManager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}, nil
}

func (m *jwtManager) GetRefreshTTL() time.Duration {
	return m.refreshTTL
}

// Методы реализации — тесты проверяют их наличие!
func (m *jwtManager) GenerateTokens(user *models.User) (*models.TokenPair, string, error) {
	// ... генерация access + refresh токенов
	claims := &models.TokenClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.accessTTL)),
			Subject:   strconv.Itoa(user.ID),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessTokenStr, err := accessToken.SignedString(m.secret)
	if err != nil {
		return nil, "", fmt.Errorf("ошибка записи Access Token'a: %w", err)
	}

	refreshBytes := make([]byte, 32)

	_, err = rand.Read(refreshBytes)
	if err != nil {
		return nil, "", err
	}

	refreshTokenStr := hex.EncodeToString(refreshBytes)

	tokenPair := &models.TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
		ExpiresIn:    int64(m.accessTTL.Seconds()),
	}

	return tokenPair, refreshTokenStr, nil
}

func (m *jwtManager) ValidateToken(tokenString string) (*models.TokenClaims, error) {
	// ... валидация и парсинг токена
	var claims models.TokenClaims

	_, err := jwt.ParseWithClaims(tokenString, &claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("неожиданный способ подписи: %v", token.Header["alg"])
			}

			return m.secret, nil
		})

	if err != nil {
		return nil, err
	}

	if claims.UserID == 0 {
		return nil, fmt.Errorf("в токене отсутствует User ID")
	}

	return &claims, nil
}

func (m *jwtManager) GenerateAccessToken(user *models.User) (string, error) {
	// ... генерация только access токена
	claims := &models.TokenClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.accessTTL)),
			Subject:   strconv.Itoa(user.ID),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenStr, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("ошибка записи Access Token'a: %w", err)
	}

	return tokenStr, nil
}
