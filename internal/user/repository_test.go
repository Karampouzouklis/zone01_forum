package user_test

import (
	"testing"

	"forum/internal/testutil"
	"forum/internal/user"
)

func TestCreate_Success(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	u := &user.User{
		Username: "alice",
		Email:    "alice@example.com",
		Password: "hashed",
		Role:     user.RoleUser,
	}
	id, err := repo.Create(u)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected positive id, got %d", id)
	}
}

// First registered user becomes admin via trigger.
func TestCreate_FirstUserBecomesAdmin(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	id, err := repo.Create(&user.User{Username: "admin", Email: "admin@example.com", Password: "x"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Role != user.RoleAdmin {
		t.Errorf("first user role = %q, want %q", got.Role, user.RoleAdmin)
	}
}

func TestCreate_DuplicateUsername(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	u := &user.User{Username: "bob", Email: "bob@example.com", Password: "x"}
	if _, err := repo.Create(u); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	u2 := &user.User{Username: "bob", Email: "other@example.com", Password: "x"}
	_, err := repo.Create(u2)
	if err != user.ErrUsernameTaken {
		t.Errorf("expected ErrUsernameTaken, got %v", err)
	}
}

func TestCreate_DuplicateEmail(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	u := &user.User{Username: "carol", Email: "carol@example.com", Password: "x"}
	if _, err := repo.Create(u); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	u2 := &user.User{Username: "carol2", Email: "carol@example.com", Password: "x"}
	_, err := repo.Create(u2)
	if err != user.ErrEmailTaken {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}

func TestGetByEmail_Found(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	if _, err := repo.Create(&user.User{Username: "dave", Email: "dave@example.com", Password: "secret"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := repo.GetByEmail("dave@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got.Username != "dave" {
		t.Errorf("username = %q, want %q", got.Username, "dave")
	}
}

func TestGetByEmail_NotFound(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	_, err := repo.GetByEmail("nobody@example.com")
	if err != user.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetByID_Found(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	id, err := repo.Create(&user.User{Username: "eve", Email: "eve@example.com", Password: "x"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.ID != id {
		t.Errorf("id = %d, want %d", got.ID, id)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	_, err := repo.GetByID(9999)
	if err != user.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
