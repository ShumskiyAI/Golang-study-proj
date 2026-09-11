package repository

import (
	"context"
	"crud/internal/models"
	"fmt"
)

func (r *Repo) CreatePost(ctx context.Context, p *models.Post) (int64, error) {
	query := `INSERT INTO posts (user_id, title, content, published, created_at) 
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("repo err: %w", err)
	}
	defer stmt.Close()

	var userID int64
	if err := stmt.QueryRowContext(ctx, p.UserID, p.Title, p.Content, p.Published, p.CreatedAt).Scan(&userID); err != nil {
		return 0, fmt.Errorf("repo err: %w", err)
	}

	return userID, nil
}

func (r *Repo) ListPostByUser(ctx context.Context, userID int64) ([]models.Post, error) {

	query := `SELECT id, title, content, published, created_at
	FROM posts
	WHERE user_id = $1
	ORDER BY created_at ASC`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repo err: %w", err)
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("repo err: %w", err)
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
			return nil, fmt.Errorf("repo err: %w", err)
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("repo err: %w", err)
	}

	return posts, nil
}
