package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"
)

func CreateSession(db *sql.DB, w http.ResponseWriter, userID int) error {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	sessionToken := hex.EncodeToString(token)
	expiresAt := time.Now().Add(24 * time.Hour)

	_, err := db.Exec(
		"INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)",
		sessionToken, userID, expiresAt,
	)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400,
	})
	return nil
}

func GetSession(db *sql.DB, r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return 0, false
	}

	var userID int
	var expiresAt time.Time

	err = db.QueryRow(
		"SELECT user_id, expires_at FROM sessions WHERE token = ?",
		cookie.Value,
	).Scan(&userID, &expiresAt)
	if err != nil {
		return 0, false
	}

	if time.Now().After(expiresAt) {
		db.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)
		return 0, false
	}

	return userID, true
}

func Logout(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil {
		db.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}
