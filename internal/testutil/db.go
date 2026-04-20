package testutil

import (
	"database/sql"
	"fmt"
	"sync/atomic"
	"testing"

	_ "modernc.org/sqlite"
)

var dbCounter uint64

// SetupDB opens an isolated in-memory SQLite database with the forum schema applied.
// Uses a unique named database with shared cache so nested queries work correctly.
// The database is automatically closed when the test finishes.
func SetupDB(t *testing.T) *sql.DB {
	t.Helper()
	name := fmt.Sprintf("file:testdb_%d?mode=memory&cache=shared&_pragma=foreign_keys(1)", atomic.AddUint64(&dbCounter, 1))
	db, err := sql.Open("sqlite", name)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	for _, stmt := range schemaStatements {
		if _, err := db.Exec(stmt); err != nil {
			db.Close()
			t.Fatalf("apply schema %q: %v", stmt[:min(len(stmt), 60)], err)
		}
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var schemaStatements = []string{
	`PRAGMA foreign_keys = ON`,

	`CREATE TABLE IF NOT EXISTS Users (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		username    VARCHAR(255) NOT NULL UNIQUE,
		email       VARCHAR(255) NOT NULL UNIQUE,
		password    VARCHAR(255) NOT NULL DEFAULT '',
		firstname   VARCHAR(255),
		lastname    VARCHAR(255),
		provider    TEXT NOT NULL DEFAULT 'local',
		provider_id TEXT NOT NULL DEFAULT '',
		role        TEXT NOT NULL DEFAULT 'user'
	)`,

	`CREATE TABLE IF NOT EXISTS Sessions (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER NOT NULL,
		token      VARCHAR(255) NOT NULL UNIQUE,
		expires_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (user_id) REFERENCES Users(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Categories (
		id   INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(255) NOT NULL UNIQUE
	)`,

	`CREATE TABLE IF NOT EXISTS Posts (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER NOT NULL,
		title      VARCHAR(255) NOT NULL,
		content    TEXT NOT NULL,
		image_path TEXT NOT NULL DEFAULT '',
		status     TEXT NOT NULL DEFAULT 'visible',
		edited_at  DATETIME,
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (user_id) REFERENCES Users(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Posts_Categories (
		post_id     INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		PRIMARY KEY (post_id, category_id),
		FOREIGN KEY (post_id)     REFERENCES Posts(id)      ON DELETE CASCADE,
		FOREIGN KEY (category_id) REFERENCES Categories(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Comments (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id    INTEGER NOT NULL,
		user_id    INTEGER NOT NULL,
		content    TEXT NOT NULL,
		status     TEXT NOT NULL DEFAULT 'visible',
		edited_at  DATETIME,
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (post_id) REFERENCES Posts(id)  ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES Users(id)  ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Interactions_Posts (
		user_id     INTEGER NOT NULL,
		post_id     INTEGER NOT NULL,
		interaction INTEGER NOT NULL CHECK (interaction IN (1, -1)),
		PRIMARY KEY (user_id, post_id),
		FOREIGN KEY (user_id) REFERENCES Users(id) ON DELETE CASCADE,
		FOREIGN KEY (post_id) REFERENCES Posts(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Interactions_Comments (
		user_id     INTEGER NOT NULL,
		comment_id  INTEGER NOT NULL,
		interaction INTEGER NOT NULL CHECK (interaction IN (1, -1)),
		PRIMARY KEY (user_id, comment_id),
		FOREIGN KEY (user_id)    REFERENCES Users(id)    ON DELETE CASCADE,
		FOREIGN KEY (comment_id) REFERENCES Comments(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Reports (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		moderator_id INTEGER NOT NULL,
		post_id      INTEGER,
		comment_id   INTEGER,
		reason       TEXT NOT NULL,
		status       TEXT NOT NULL DEFAULT 'pending',
		admin_reply  TEXT NOT NULL DEFAULT '',
		created_at   DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (moderator_id) REFERENCES Users(id)    ON DELETE CASCADE,
		FOREIGN KEY (post_id)      REFERENCES Posts(id)    ON DELETE CASCADE,
		FOREIGN KEY (comment_id)   REFERENCES Comments(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Notifications (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER NOT NULL,
		actor_id   INTEGER NOT NULL,
		type       TEXT NOT NULL,
		post_id    INTEGER,
		comment_id INTEGER,
		is_read    INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (user_id)  REFERENCES Users(id) ON DELETE CASCADE,
		FOREIGN KEY (actor_id) REFERENCES Users(id) ON DELETE CASCADE
	)`,

	`CREATE TABLE IF NOT EXISTS Moderator_Requests (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER NOT NULL UNIQUE,
		status     TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL DEFAULT (datetime('now')),
		FOREIGN KEY (user_id) REFERENCES Users(id) ON DELETE CASCADE
	)`,

	`CREATE TRIGGER IF NOT EXISTS first_user_admin
	AFTER INSERT ON Users
	WHEN (SELECT COUNT(*) FROM Users) = 1
	BEGIN
		UPDATE Users SET role = 'admin' WHERE id = NEW.id;
	END`,

	`INSERT OR IGNORE INTO Categories (name) VALUES
		('General'), ('Technology'), ('Science'), ('Sports'),
		('Entertainment'), ('Politics'), ('Health'), ('Other')`,
}
