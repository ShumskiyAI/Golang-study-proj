package repository

import (
	"context"
	"crud/internal/models"
	"database/sql"
	"fmt"
)

func (r *Repo) CreateUser(ctx context.Context, u *models.User) (int64, error) {
	query := `INSERT INTO users (username, email, age, created_at) VALUES
	($1, $2, $3, $4)
	RETURNING id`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("repo err: %w", err)
	}
	defer stmt.Close()

	var userID int64
	err = stmt.QueryRowContext(ctx, u.Username, u.Email, u.Age, u.CreatedAt).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("repo err: %w", err)
	}

	return userID, nil
}

func (r *Repo) GetUserByID(ctx context.Context, id int64) (*models.User, error) {

	query := `SELECT id, username, email, age, created_at
	FROM users
	WHERE id = $1`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repo err: %w", err)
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
			return nil, fmt.Errorf("repo err: user is not found %w", err)
		}
		return nil, fmt.Errorf("repo err: %w", err)
	}

	return user, nil
}

func (r *Repo) UpdateUserEmail(ctx context.Context, id int64, email string) error {

	query := `UPDATE users
	SET email = $1
	WHERE id = $2`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("repo err: %w", err)
	}
	defer stmt.Close()

	result, err := stmt.ExecContext(ctx, email, id)
	if err != nil {
		return fmt.Errorf("repo err: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo err: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("repo err: no rows affected")
	}

	return nil
}

func (r *Repo) DeleteUser(ctx context.Context, id int64) error {

	query := `DELETE FROM users
	WHERE id = $1`

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("repo err: %w", err)
	}
	defer stmt.Close()

	result, err := stmt.ExecContext(ctx, id)
	if err != nil {
		return fmt.Errorf("repo err: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo err: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("repo err: no rows affected")
	}

	return nil
}
