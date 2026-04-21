package notification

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

func TestNotificationCreateAndUnreadCount(t *testing.T) {
	d := setupDB(t)
	defer d.Close()

	repo := NewRepository(d)

	actor := createUser(t, d, "actor")
	owner := createUser(t, d, "owner")
	postID := createPost(t, d, owner, "P")

	n, err := repo.Create(owner, actor, "like_post", &postID, nil)
	if err != nil {
		t.Fatalf("create notif: %v", err)
	}
	if n == nil {
		t.Fatalf("expected notification, got nil")
	}

	cnt := repo.UnreadCount(owner)
	if cnt != 1 {
		t.Fatalf("expected unread 1, got %d", cnt)
	}

	// GetForUser should return the notification with actor username and post title
	notifs, err := repo.GetForUser(owner)
	if err != nil {
		t.Fatalf("get for user: %v", err)
	}
	if len(notifs) != 1 {
		t.Fatalf("expected 1 notif, got %d", len(notifs))
	}
	if notifs[0].ActorID != actor {
		t.Fatalf("actor id mismatch")
	}

	// Mark read
	if err := repo.MarkAllRead(owner); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if got := repo.UnreadCount(owner); got != 0 {
		t.Fatalf("expected unread 0 after mark, got %d", got)
	}
}
