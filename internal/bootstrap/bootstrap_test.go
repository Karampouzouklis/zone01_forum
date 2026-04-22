package bootstrap_test

import (
	"testing"

	"forum/internal/bootstrap"
	"forum/internal/testutil"
	"forum/internal/user"
)

func TestEnsureInitialDataCreatesAdminFromConfig(t *testing.T) {
	db := testutil.SetupDB(t)

	result, err := bootstrap.EnsureInitialData(db, bootstrap.AdminConfig{
		Username: "admin",
		Email:    "admin@example.com",
		Password: "adminpass123",
	})
	if err != nil {
		t.Fatalf("EnsureInitialData: %v", err)
	}
	if !result.AdminCreated {
		t.Fatal("expected bootstrap admin to be created")
	}

	repo := user.NewRepository(db)
	admin, err := repo.GetByEmail("admin@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if admin.Role != user.RoleAdmin {
		t.Fatalf("admin role = %q, want %q", admin.Role, user.RoleAdmin)
	}
}

func TestEnsureInitialDataRequiresExplicitAdminConfig(t *testing.T) {
	db := testutil.SetupDB(t)

	result, err := bootstrap.EnsureInitialData(db, bootstrap.AdminConfig{})
	if err != nil {
		t.Fatalf("EnsureInitialData: %v", err)
	}
	if !result.AdminMissingConfig {
		t.Fatal("expected missing admin config to be reported")
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM Users WHERE role = ?`, user.RoleAdmin).Scan(&count); err != nil {
		t.Fatalf("count admins: %v", err)
	}
	if count != 0 {
		t.Fatalf("admin count = %d, want 0", count)
	}
}

func TestSeedMockDataIsIdempotent(t *testing.T) {
	db := testutil.SetupDB(t)

	if _, err := bootstrap.EnsureInitialData(db, bootstrap.AdminConfig{
		Username: "admin",
		Email:    "admin@example.com",
		Password: "adminpass123",
	}); err != nil {
		t.Fatalf("EnsureInitialData: %v", err)
	}

	first, err := bootstrap.SeedMockData(db)
	if err != nil {
		t.Fatalf("SeedMockData first run: %v", err)
	}
	second, err := bootstrap.SeedMockData(db)
	if err != nil {
		t.Fatalf("SeedMockData second run: %v", err)
	}

	if first.UsersCreated == 0 || first.PostsCreated == 0 || first.CommentsCreated == 0 {
		t.Fatalf("first seed result looks empty: %+v", first)
	}
	if second.UsersCreated != 0 || second.PostsCreated != 0 || second.CommentsCreated != 0 || second.ReactionsCreated != 0 {
		t.Fatalf("second seed should be idempotent, got %+v", second)
	}
}
