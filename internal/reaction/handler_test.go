package reaction

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"forum/internal/auth"
	"forum/internal/notification"

	"forum/internal/testutil"
	"forum/internal/user"
)

func TestReactPost_CreatesNotification(t *testing.T) {
	db := testutil.SetupDB(t)

	userRepo := user.NewRepository(db)
	sessionRepo := auth.NewSessionRepository(db)
	reactionRepo := NewRepository(db)

	// create users
	actorID, _ := userRepo.Create(&user.User{Username: "actor", Email: "a@example.com", Password: "x"})
	ownerID, _ := userRepo.Create(&user.User{Username: "owner", Email: "o@example.com", Password: "x"})

	// create post owned by owner (insert directly to avoid import cycles)
	res, err := db.Exec(`INSERT INTO Posts (user_id, title, content) VALUES (?, ?, ?)`, ownerID, "T", "C")
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}
	pid, _ := res.LastInsertId()

	// create session for actor
	s, err := sessionRepo.Create(actorID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	// build handler chain: LoadUser -> reaction.Handler.ReactPost
	authSvc := auth.NewService(userRepo, sessionRepo)
	rHandler := NewHandler(reactionRepo)

	form := url.Values{}
	form.Set("id", strconv.FormatInt(pid, 10))
	form.Set("value", "1")

	req := httptest.NewRequest(http.MethodPost, "/react/post", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session_token", Value: s.Token})

	rr := httptest.NewRecorder()
	authSvc.LoadUser(http.HandlerFunc(rHandler.ReactPost)).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body: %s", rr.Code, rr.Body.String())
	}

	// verify notification in DB
	nr := notification.NewRepository(db)
	if cnt := nr.UnreadCount(ownerID); cnt != 1 {
		t.Fatalf("expected unread 1 for owner, got %d", cnt)
	}
}
