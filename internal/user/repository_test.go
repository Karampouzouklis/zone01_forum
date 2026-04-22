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

func TestCreate_FirstUserDefaultsToRegularUser(t *testing.T) {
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
	if got.Role != user.RoleUser {
		t.Errorf("first user role = %q, want %q", got.Role, user.RoleUser)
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

func TestFindOrCreateOAuth_UsesEmailForUsernameBase(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	id, err := repo.FindOrCreateOAuth(&user.User{
		Provider:   "google",
		ProviderID: "provider-1",
		Email:      "maria@example.com",
		Username:   "Maria",
	})
	if err != nil {
		t.Fatalf("FindOrCreateOAuth: %v", err)
	}

	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Username != "maria@example.com" {
		t.Fatalf("username = %q, want %q", got.Username, "maria@example.com")
	}
}

func TestFindOrCreateOAuth_RetriesWhenEmailBasedUsernameCollides(t *testing.T) {
	db := testutil.SetupDB(t)
	repo := user.NewRepository(db)

	if _, err := repo.Create(&user.User{
		Username: "alex@example.com",
		Email:    "alex@local.example.com",
		Password: "x",
	}); err != nil {
		t.Fatalf("Create local user: %v", err)
	}

	id, err := repo.FindOrCreateOAuth(&user.User{
		Provider:   "github",
		ProviderID: "provider-2",
		Email:      "alex@example.com",
		Username:   "different-provider-name",
	})
	if err != nil {
		t.Fatalf("FindOrCreateOAuth: %v", err)
	}

	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Username == "alex@example.com" {
		t.Fatalf("username should not remain the colliding base %q", got.Username)
	}
	if len(got.Username) <= len("alex@example.com_") || got.Username[:17] != "alex@example.com_" {
		t.Fatalf("username = %q, want prefix %q", got.Username, "alex@example.com_")
	}
}
