package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"security-jwt/internal/auth"
	"security-jwt/internal/models"
	"security-jwt/internal/repository"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo       repository.UserRepository
	jwtManager auth.JWTManager
}

func NewAuthService(repo repository.UserRepository, jwt auth.JWTManager) *AuthService {
	return &AuthService{repo: repo, jwtManager: jwt}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (*models.TokenPair, error) {
	if len(password) < 8 {
		return nil, fmt.Errorf("пароль должен быть минимум 8 символов")
	}

	passwordHashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	passwordHash := string(passwordHashBytes)

	user, err := s.repo.CreateUser(ctx, email, passwordHash)
	if err != nil {
		return nil, err
	}

	tokenPair, refreshToken, err := s.jwtManager.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	refreshTokenHash := sha256.Sum256([]byte(refreshToken))

	err = s.repo.SaveRefreshToken(
		ctx,
		user.ID,
		hex.EncodeToString(refreshTokenHash[:]),
		time.Now().Add(s.jwtManager.GetRefreshTTL()),
	)
	if err != nil {
		return nil, err
	}

	return tokenPair, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*models.TokenPair, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	tokenPair, refreshToken, err := s.jwtManager.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	refreshTokenHash := sha256.Sum256([]byte(refreshToken))

	err = s.repo.SaveRefreshToken(
		ctx,
		user.ID,
		hex.EncodeToString(refreshTokenHash[:]),
		time.Now().Add(s.jwtManager.GetRefreshTTL()),
	)
	if err != nil {
		return nil, err
	}

	return tokenPair, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*models.TokenPair, error) {
	refreshTokenHash := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(refreshTokenHash[:])

	storedToken, err := s.repo.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("невалидный refresh token")
		}
		return nil, err
	}

	if storedToken.RevokedAt != nil {
		return nil, fmt.Errorf("Refresh Token уже отменён")
	}

	if storedToken.ExpiresAt.Before(time.Now()) {
		return nil, fmt.Errorf("Refresh Token истёк")
	}

	user, err := s.repo.GetUserByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("пользователь не найден")
	}

	err = s.repo.RevokeRefreshToken(ctx, tokenHash)
	if err != nil {
		return nil, err
	}

	tokenPair, newRefreshToken, err := s.jwtManager.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	newRefreshTokenHash := sha256.Sum256([]byte(newRefreshToken))

	err = s.repo.SaveRefreshToken(
		ctx,
		user.ID,
		hex.EncodeToString(newRefreshTokenHash[:]),
		time.Now().Add(s.jwtManager.GetRefreshTTL()),
	)
	if err != nil {
		return nil, err
	}

	return tokenPair, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	refreshTokenHash := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(refreshTokenHash[:])

	storedToken, err := s.repo.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("невалидный Refresh Token")
		}
		return fmt.Errorf("ошибка при поиске токена: %w", err)
	}

	if storedToken.RevokedAt != nil {
		log.Println("Токен уже отменён. Успешный logout")
		return nil
	}

	if time.Now().After(storedToken.ExpiresAt) {
		log.Println("Токен истёк. Успешный logout")
		return nil
	}

	err = s.repo.RevokeRefreshToken(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("не удалось отозвать токен: %w", err)
	}

	return nil
}
