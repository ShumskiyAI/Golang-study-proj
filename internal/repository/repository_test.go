package repository

import (
	"context"
	"crud/internal/models"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func execSchema(db *sql.DB) {
	schema := `CREATE TABLE IF NOT EXISTS users (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		username  TEXT UNIQUE NOT NULL,
		email     TEXT UNIQUE NOT NULL,
		age       INTEGER CHECK (age >= 18),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS posts (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER NOT NULL,
		title      TEXT NOT NULL,
		content    TEXT,
		published  BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	`
	_, err := db.Exec(schema)
	if err != nil {
		panic(fmt.Sprintf("failed to exec schema: %v", err))
	}
}

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)

	db.SetMaxOpenConns(1)

	_, err = db.Exec("PRAGMA foreign_keys = ON;")
	require.NoError(t, err)

	execSchema(db)

	return db
}

func TestUserLifecycle(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepo(db)
	ctx := context.Background()
	now := time.Now().UTC()

	user := &models.User{
		Username:  "testuser",
		Email:     "test@example.com",
		Age:       25,
		CreatedAt: now,
	}
	id, err := repo.CreateUser(ctx, user)
	assert.NoError(t, err)
	assert.True(t, id > 0)

	found, err := repo.GetUserByID(ctx, id)
	assert.NoError(t, err)
	assert.Equal(t, user.Username, found.Username)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.Age, found.Age)

	newEmail := "new@example.com"
	err = repo.UpdateUserEmail(ctx, id, newEmail)
	assert.NoError(t, err)

	found, err = repo.GetUserByID(ctx, id)
	assert.NoError(t, err)
	assert.Equal(t, newEmail, found.Email)

	err = repo.DeleteUser(ctx, id)
	assert.NoError(t, err)

	_, err = repo.GetUserByID(ctx, id)
	assert.Error(t, err)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}

func TestPostLifecycle(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepo(db)
	ctx := context.Background()
	now := time.Now().UTC()

	user := &models.User{
		Username:  "postuser",
		Email:     "post@example.com",
		Age:       25,
		CreatedAt: now,
	}
	userID, err := repo.CreateUser(ctx, user)
	require.NoError(t, err)

	post := &models.Post{
		UserID:    userID,
		Title:     "Test Post",
		Content:   "Test Content",
		Published: true,
		CreatedAt: now,
	}
	postID, err := repo.CreatePost(ctx, post)
	assert.NoError(t, err)
	assert.True(t, postID > 0)

	posts, err := repo.ListPostByUser(ctx, userID)
	assert.NoError(t, err)
	assert.Len(t, posts, 1)
	assert.Equal(t, post.Title, posts[0].Title)
	assert.Equal(t, post.Content, posts[0].Content)
	assert.Equal(t, post.Published, posts[0].Published)

	posts, err = repo.ListPostByUser(ctx, 999)
	assert.NoError(t, err)
	assert.Empty(t, posts)
}

func TestAgeConstraint(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepo(db)
	ctx := context.Background()
	now := time.Now().UTC()

	user := &models.User{
		Username:  "younguser",
		Email:     "young@example.com",
		Age:       17,
		CreatedAt: now,
	}

	_, err := repo.CreateUser(ctx, user)
	assert.Error(t, err)
}

func TestConcurrentCreateUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepo(db)
	ctx := context.Background()

	const goroutines = 5
	var wg sync.WaitGroup
	wg.Add(goroutines)

	ids := make(chan int64, goroutines)
	errors := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		go func(num int) {
			defer wg.Done()

			user := &models.User{
				Username: fmt.Sprintf("concurrent%d", num),
				Email:    fmt.Sprintf("concurrent%d@test.com", num),
				Age:      20 + num,
			}

			id, err := repo.CreateUser(ctx, user)
			if err != nil {
				errors <- err
				return
			}
			ids <- id
		}(i)
	}

	wg.Wait()
	close(ids)
	close(errors)

	for err := range errors {
		t.Errorf("ошибка конкурентного создания юзера: %v", err)
	}

	createdIDs := make([]int64, 0, goroutines)
	for id := range ids {
		createdIDs = append(createdIDs, id)
	}

	assert.Len(t, createdIDs, goroutines, "нужно создать %d юзеров", goroutines)

	idMap := make(map[int64]bool)
	for _, id := range createdIDs {
		assert.False(t, idMap[id], "ID %d должен быть уникальным", id)
		idMap[id] = true
	}

	expectedUsernames := make(map[string]bool)
	for i := 0; i < goroutines; i++ {
		expectedUsernames[fmt.Sprintf("concurrent%d", i)] = true
	}

	for _, id := range createdIDs {
		user, err := repo.GetUserByID(ctx, id)
		assert.NoError(t, err, "должно найти user с ID %d", id)
		assert.True(t, expectedUsernames[user.Username],
			"неожиданный username %s для ID %d", user.Username, id)

		delete(expectedUsernames, user.Username)
	}

	assert.Empty(t, expectedUsernames, "все usernames должны быть найдены")
}

func TestUpdateDeleteNonExistent(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepo(db)
	ctx := context.Background()

	err := repo.UpdateUserEmail(ctx, 999, "nonexistent@example.com")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no rows affected")

	err = repo.DeleteUser(ctx, 999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no rows affected")
}
