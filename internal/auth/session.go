package auth

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/gofrs/uuid/v5"

	"forum/internal/user"
)

const (
	cookieName      = "session_token"
	flashCookieName = "auth_flash"
	sessionTTL      = 24 * time.Hour
)

var ErrSessionExpired = errors.New("session expired")
var ErrSessionNotFound = errors.New("session not found")

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(userID int64) (*user.Session, error) {
	id, err := uuid.NewV4()
	if err != nil {
		return nil, fmt.Errorf("generate uuid: %w", err)
	}

	s := &user.Session{
		UserID:    userID,
		Token:     id.String(),
		ExpiresAt: time.Now().Add(sessionTTL),
		CreatedAt: time.Now(),
	}

	if _, err = r.db.Exec(`DELETE FROM Sessions WHERE user_id = ?`, s.UserID); err != nil {
		return nil, fmt.Errorf("delete old sessions: %w", err)
	}

	res, err := r.db.Exec(
		`INSERT INTO Sessions (user_id, token, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		s.UserID, s.Token, s.ExpiresAt, s.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	s.ID, _ = res.LastInsertId()
	return s, nil
}

func (r *SessionRepository) GetByToken(token string) (*user.Session, error) {
	s := &user.Session{}
	err := r.db.QueryRow(
		`SELECT id, user_id, token, expires_at, created_at FROM Sessions WHERE token = ?`, token,
	).Scan(&s.ID, &s.UserID, &s.Token, &s.ExpiresAt, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	if time.Now().After(s.ExpiresAt) {
		_ = r.Delete(token)
		return nil, ErrSessionExpired
	}
	return s, nil
}

func (r *SessionRepository) Delete(token string) error {
	_, err := r.db.Exec(`DELETE FROM Sessions WHERE token = ?`, token)
	return err
}

func (r *SessionRepository) DeleteExpired() error {
	_, err := r.db.Exec(`DELETE FROM Sessions WHERE expires_at < datetime('now')`)
	return err
}

// SetCookie writes the session cookie to the response.
func SetCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Expires:  expires,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearCookie removes the session cookie.
func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		Path:     "/",
		HttpOnly: true,
	})
}

// TokenFromRequest extracts the session token from the cookie.
func TokenFromRequest(r *http.Request) (string, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "", ErrSessionNotFound
	}
	return c.Value, nil
}

// SetFlashMessage stores a short-lived auth message for the next request.
func SetFlashMessage(w http.ResponseWriter, message string) {
	http.SetCookie(w, &http.Cookie{
		Name:     flashCookieName,
		Value:    url.QueryEscape(message),
		Path:     "/",
		MaxAge:   60,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// PopFlashMessage returns the flash message and clears it.
func PopFlashMessage(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie(flashCookieName)
	if err != nil || c.Value == "" {
		return ""
	}

	clearFlashMessage(w)

	msg, err := url.QueryUnescape(c.Value)
	if err != nil {
		return ""
	}
	return msg
}

func clearFlashMessage(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     flashCookieName,
		Value:    "",
		Expires:  time.Unix(0, 0),
		Path:     "/",
		HttpOnly: true,
	})
}
