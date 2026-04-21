package post_test

import (
	"testing"

	"forum/internal/post"
	"forum/internal/testutil"
	"forum/internal/user"
)

// insertUser inserts a user directly and returns its ID.
func insertUser(t *testing.T, db interface{ Exec(string, ...any) (interface{}, error) }) {
	t.Helper()
}

// seedUser inserts a user and returns the ID.
func seedUser(t *testing.T, repo *user.Repository, username string) int64 {
	t.Helper()
	id, err := repo.Create(&user.User{
		Username: username,
		Email:    username + "@example.com",
		Password: "x",
	})
	if err != nil {
		t.Fatalf("seedUser %q: %v", username, err)
	}
	return id
}

func TestPostCreate_Success(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)
	userRepo := user.NewRepository(db)

	uid := seedUser(t, userRepo, "alice")
	p := &post.Post{UserID: uid, Title: "Hello", Content: "World"}

	id, err := repo.Create(p, nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected positive id, got %d", id)
	}
}

func TestPostCreate_WithCategories(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)
	userRepo := user.NewRepository(db)

	uid := seedUser(t, userRepo, "bob")
	p := &post.Post{UserID: uid, Title: "Tech post", Content: "Content"}

	// Category ID 2 = Technology (seeded by schema)
	id, err := repo.Create(p, []int64{2})
	if err != nil {
		t.Fatalf("Create with categories: %v", err)
	}

	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if len(got.Categories) != 1 || got.Categories[0] != "Technology" {
		t.Errorf("categories = %v, want [Technology]", got.Categories)
	}
}

func TestPostGetByID_Found(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)
	userRepo := user.NewRepository(db)

	uid := seedUser(t, userRepo, "carol")
	id, _ := repo.Create(&post.Post{UserID: uid, Title: "My Post", Content: "Body"}, nil)

	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "My Post" {
		t.Errorf("title = %q, want %q", got.Title, "My Post")
	}
}

func TestPostGetByID_NotFound(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)

	_, err := repo.GetByID(9999)
	if err != post.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestPostGetAll(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)
	userRepo := user.NewRepository(db)

	uid := seedUser(t, userRepo, "dave")
	repo.Create(&post.Post{UserID: uid, Title: "A", Content: "a"}, nil)
	repo.Create(&post.Post{UserID: uid, Title: "B", Content: "b"}, nil)

	posts, err := repo.GetAll(0, 0, false)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("got %d posts, want 2", len(posts))
	}
}

func TestPostEdit(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)
	userRepo := user.NewRepository(db)

	uid := seedUser(t, userRepo, "eve")
	id, _ := repo.Create(&post.Post{UserID: uid, Title: "Old", Content: "Old content"}, nil)

	if err := repo.Edit(id, "New Title", "New content"); err != nil {
		t.Fatalf("Edit: %v", err)
	}
	got, _ := repo.GetByID(id)
	if got.Title != "New Title" {
		t.Errorf("title after edit = %q, want %q", got.Title, "New Title")
	}
}

func TestPostDelete_SoftDelete(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := post.NewRepository(db)
	userRepo := user.NewRepository(db)

	uid := seedUser(t, userRepo, "frank")
	id, _ := repo.Create(&post.Post{UserID: uid, Title: "To delete", Content: "x"}, nil)

	if err := repo.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	// Soft-deleted posts are not returned by GetByID
	_, err := repo.GetByID(id)
	if err != post.ErrNotFound {
		t.Errorf("expected ErrNotFound after soft delete, got %v", err)
	}
}
