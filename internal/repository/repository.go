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
	ByID(ctx context.Context, id int64) (*models.User, error)
	UpdateEmail(ctx context.Context, id int64, email string) error
	Delete(ctx context.Context, id int64) error
}

type PostRepo interface {
	CreatePost(ctx context.Context, p *models.Post) (int64, error)
	ListByUser(ctx context.Context, userID int64) ([]models.Post, error)
}

func (r *Repo) CreateUser(ctx context.Context, u *models.User) (int64, error) {
	query := `
	INSERT INTO users (username, email, age, created_at) VALUES
	($1, $2, $3, $4)
	RETURNING id`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("repo: %w", err)
	}
	defer stmt.Close()

	var userID int64
	err = stmt.QueryRowContext(ctx, u.Username, u.Email, u.Age, u.CreatedAt).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("repo: %w", err)
	}

	return userID, nil
}

func (r *Repo) ByID(ctx context.Context, id int64) (*models.User, error) {

	query := `
	SELECT id, username, email, age, created_at
	FROM users
	WHERE id = $1`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repo: %w", err)
	}
	defer stmt.Close()

	user := &models.User{}
	err = stmt.QueryRowContext(ctx, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Age,
		&user.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("repo: user не найден %w", err)
		}
		return nil, fmt.Errorf("repo: %w", err)
	}

	return user, nil
}

func (r *Repo) UpdateEmail(ctx context.Context, id int64, email string) error {

	query := `
	UPDATE users
	SET email = $1
	WHERE id = $2`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}
	defer stmt.Close()

	result, err := stmt.ExecContext(ctx, email, id)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no rows affected")
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, id int64) error {

	query := `
	DELETE FROM users
	WHERE id = $1`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}
	defer stmt.Close()

	result, err := stmt.ExecContext(ctx, id)
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no rows affected")
	}

	return nil
}

func (r *Repo) CreatePost(ctx context.Context, p *models.Post) (int64, error) {
	query := `
	INSERT INTO posts (user_id, title, content, published, created_at) VALUES
	($1, $2, $3, $4, $5)
	RETURNING id`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("repo: %w", err)
	}
	defer stmt.Close()

	var userID int64
	if err := stmt.QueryRowContext(ctx, p.UserID, p.Title, p.Content, p.Published, p.CreatedAt).Scan(&userID); err != nil {
		return 0, fmt.Errorf("repo: %w", err)
	}

	return userID, nil
}

func (r *Repo) ListByUser(ctx context.Context, userID int64) ([]models.Post, error) {

	query := `
	SELECT id, title, content, published, created_at
	FROM posts
	WHERE user_id = $1
	ORDER BY created_at ASC`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repo: %w", err)
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("repo: %w", err)
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post
		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.Published,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("repo: %w", err)
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("repo: %w", err)
	}

	return posts, nil
}
