package auth_test

import (
	"errors"
	"testing"

	"forum/internal/auth"
	"forum/internal/testutil"
	"forum/internal/user"
)

func newService(t *testing.T) *auth.Service {
	t.Helper()
	db := testutil.SetupDB(t)
	users := user.NewRepository(db)
	sessions := auth.NewSessionRepository(db)
	return auth.NewService(users, sessions)
}

func TestRegister_Success(t *testing.T) {
	svc := newService(t)

	u, err := svc.Register("alice", "alice@example.com", "password123", "Alice", "Smith")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.ID <= 0 {
		t.Error("expected positive user ID")
	}
	if u.Password != "" {
		t.Error("Register should not return password hash")
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Register("bob", "bob@example.com", "pass123", "", ""); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	_, err := svc.Register("bob", "bob2@example.com", "pass123", "", "")
	if !errors.Is(err, user.ErrUsernameTaken) {
		t.Errorf("expected ErrUsernameTaken, got %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Register("carol", "carol@example.com", "mypassword", "", ""); err != nil {
		t.Fatalf("Register: %v", err)
	}
	sess, err := svc.Login("carol@example.com", "mypassword")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if sess.Token == "" {
		t.Error("expected non-empty session token")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Register("dave", "dave@example.com", "correctpass", "", ""); err != nil {
		t.Fatalf("Register: %v", err)
	}
	_, err := svc.Login("dave@example.com", "wrongpass")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc := newService(t)

	_, err := svc.Login("nobody@example.com", "pass")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestGetUserFromToken_Valid(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Register("eve", "eve@example.com", "pass123", "", ""); err != nil {
		t.Fatalf("Register: %v", err)
	}
	sess, err := svc.Login("eve@example.com", "pass123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	u, err := svc.GetUserFromToken(sess.Token)
	if err != nil {
		t.Fatalf("GetUserFromToken: %v", err)
	}
	if u.Email != "eve@example.com" {
		t.Errorf("email = %q, want %q", u.Email, "eve@example.com")
	}
}

func TestGetUserFromToken_Invalid(t *testing.T) {
	svc := newService(t)

	_, err := svc.GetUserFromToken("nonexistent-token")
	if err == nil {
		t.Error("expected error for invalid token, got nil")
	}
}

func TestLogout_InvalidatesToken(t *testing.T) {
	svc := newService(t)

	if _, err := svc.Register("frank", "frank@example.com", "pass123", "", ""); err != nil {
		t.Fatalf("Register: %v", err)
	}
	sess, _ := svc.Login("frank@example.com", "pass123")

	if err := svc.Logout(sess.Token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	_, err := svc.GetUserFromToken(sess.Token)
	if err == nil {
		t.Error("expected error after logout, got nil")
	}
}
