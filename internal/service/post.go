package service

import "crud/internal/repository"

type PostService struct {
	posts repository.PostRepo
	users repository.UserRepo // для проверки автора
}
