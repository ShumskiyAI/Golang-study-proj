package service

import (
	"crud/internal/auth"
	"crud/internal/repository"
)

type AuthService struct {
	users      repository.UserRepo
	jwtManager auth.JWTManager
}
