package notification

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"forum/internal/auth"
	"forum/internal/testutil"
	"forum/internal/user"
)

func TestCount_ReturnsUnread(t *testing.T) {
	db := testutil.SetupDB(t)

	userRepo := user.NewRepository(db)
	sessionRepo := auth.NewSessionRepository(db)
	notifRepo := NewRepository(db)

	ownerID, _ := userRepo.Create(&user.User{Username: "owner", Email: "o@example.com", Password: "x"})
	actorID, _ := userRepo.Create(&user.User{Username: "actor", Email: "a@example.com", Password: "x"})

	// create two notifications
	_, _ = notifRepo.Create(ownerID, actorID, "like_post", nil, nil)
	_, _ = notifRepo.Create(ownerID, actorID, "comment", nil, nil)

	s, err := sessionRepo.Create(ownerID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	authSvc := auth.NewService(userRepo, sessionRepo)
	h := NewHandler(notifRepo)

	req := httptest.NewRequest(http.MethodGet, "/notifications/count", nil)
	req.AddCookie(&http.Cookie{Name: "session_token", Value: s.Token})
	rr := httptest.NewRecorder()

	authSvc.LoadUser(http.HandlerFunc(h.Count)).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}
}
