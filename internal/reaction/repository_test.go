package reaction

import (
	"database/sql"
	"testing"

	"forum/internal/db"
)

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	d, err := db.Init(":memory:")
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	return d
}

func createUser(t *testing.T, d *sql.DB, username string) int64 {
	t.Helper()
	res, err := d.Exec(`INSERT INTO Users (username, email, password) VALUES (?, ?, '')`, username, username+"@example.test")
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func createPost(t *testing.T, d *sql.DB, userID int64, title string) int64 {
	t.Helper()
	res, err := d.Exec(`INSERT INTO Posts (user_id, title, content) VALUES (?, ?, '')`, userID, title)
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func TestUpsertPostAndCounts(t *testing.T) {
	d := setupDB(t)
	defer d.Close()

	repo := NewRepository(d)

	userA := createUser(t, d, "alice")
	userB := createUser(t, d, "bob")

	postID := createPost(t, d, userB, "Hello")

	// Initially zero
	likes, dislikes := repo.CountPost(postID)
	if likes != 0 || dislikes != 0 {
		t.Fatalf("expected 0/0, got %d/%d", likes, dislikes)
	}

	// Alice likes the post
	if err := repo.UpsertPost(userA, postID, 1); err != nil {
		t.Fatalf("upsert like: %v", err)
	}
	likes, dislikes = repo.CountPost(postID)
	if likes != 1 || dislikes != 0 {
		t.Fatalf("expected 1/0 after like, got %d/%d", likes, dislikes)
	}
	if got := repo.GetUserPost(userA, postID); got != 1 {
		t.Fatalf("expected user reaction 1, got %d", got)
	}

	// Toggle same like -> removes
	if err := repo.UpsertPost(userA, postID, 1); err != nil {
		t.Fatalf("toggle like: %v", err)
	}
	likes, dislikes = repo.CountPost(postID)
	if likes != 0 || dislikes != 0 {
		t.Fatalf("expected 0/0 after toggle, got %d/%d", likes, dislikes)
	}

	// Set dislike
	if err := repo.UpsertPost(userA, postID, -1); err != nil {
		t.Fatalf("upsert dislike: %v", err)
	}
	likes, dislikes = repo.CountPost(postID)
	if likes != 0 || dislikes != 1 {
		t.Fatalf("expected 0/1 after dislike, got %d/%d", likes, dislikes)
	}
	if got := repo.GetUserPost(userA, postID); got != -1 {
		t.Fatalf("expected user reaction -1, got %d", got)
	}
}
