package service

import (
	"crud/internal/repository"
)

// type UserRepo interface {
// 	CreateUser(ctx context.Context, u *models.User) (int64, error)
// 	GetUserByID(ctx context.Context, id int64) (*models.User, error)
// 	UpdateUserEmail(ctx context.Context, id int64, email string) error
// 	DeleteUser(ctx context.Context, id int64) error
// }

type UserService struct {
	users repository.UserRepo
}

func (s UserService) CreateUser()      {}
func (s UserService) GetUserByID()     {}
func (s UserService) UpdateUserEmail() {}
func (s UserService) DeleteUser()      {}
