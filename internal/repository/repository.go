package repository

import (
	"context"
	"crud/internal/models"
	"database/sql"
	"fmt"
)

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo {

	db.SetMaxOpenConns(1)

	_, err := db.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		fmt.Printf("repo: %v", err)
	}

	return &Repo{db: db}
}

type UserRepo interface {
	CreateUser(ctx context.Context, u *models.User) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.User, error)
	UpdateUserEmail(ctx context.Context, id int64, email string) error
	DeleteUser(ctx context.Context, id int64) error
}

type PostRepo interface {
	CreatePost(ctx context.Context, p *models.Post) (int64, error)
	ListPostByUser(ctx context.Context, userID int64) ([]models.Post, error)
}
