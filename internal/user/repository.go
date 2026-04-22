package user

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gofrs/uuid/v5"
)

var ErrNotFound = errors.New("user not found")
var ErrDuplicate = errors.New("email or username already taken")
var ErrEmailTaken = errors.New("email already registered")
var ErrUsernameTaken = errors.New("username already taken")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(u *User) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO Users (username, email, password, firstname, lastname)
		 VALUES (?, ?, ?, ?, ?)`,
		u.Username, u.Email, u.Password, u.Firstname, u.Lastname,
	)
	if err != nil {
		return 0, friendlyDuplicateErr(err)
	}
	return res.LastInsertId()
}

func (r *Repository) GetByEmail(email string) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(
		`SELECT id, username, email, password, COALESCE(firstname,''), COALESCE(lastname,''), role
		 FROM Users WHERE email = ?`, email,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Firstname, &u.Lastname, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) GetByID(id int64) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(
		`SELECT id, username, email, password, COALESCE(firstname,''), COALESCE(lastname,''), role
		 FROM Users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Firstname, &u.Lastname, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) Count() (int, error) {
	var total int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM Users`).Scan(&total)
	return total, err
}

// GetByProvider finds a user by OAuth provider + provider-scoped ID.
func (r *Repository) GetByProvider(provider, providerID string) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(
		`SELECT id, username, email, password, COALESCE(firstname,''), COALESCE(lastname,''), provider, provider_id, role
		 FROM Users WHERE provider = ? AND provider_id = ?`, provider, providerID,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Firstname, &u.Lastname, &u.Provider, &u.ProviderID, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// FindOrCreateOAuth returns the existing user for this OAuth identity, or creates one.
// It retries with a UUID suffix if the desired username is already taken.
func (r *Repository) FindOrCreateOAuth(u *User) (int64, error) {
	existing, err := r.GetByProvider(u.Provider, u.ProviderID)
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return 0, err
	}

	base := oauthUsernameBase(u)
	if base == "" {
		base = u.Provider + "_user"
	}

	username := base
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			id, _ := uuid.NewV4()
			username = fmt.Sprintf("%s_%s", base, id.String()[:4])
		}
		res, insertErr := r.db.Exec(
			`INSERT INTO Users (username, email, password, provider, provider_id) VALUES (?, ?, ?, ?, ?)`,
			username, u.Email, u.Password, u.Provider, u.ProviderID,
		)
		if insertErr == nil {
			id, _ := res.LastInsertId()
			return id, nil
		}
		// Email already taken by a local account — reuse that account.
		if strings.Contains(insertErr.Error(), "Users.email") {
			existing, err := r.GetByEmail(u.Email)
			if err == nil {
				return existing.ID, nil
			}
			return 0, ErrEmailTaken
		}
		// Stop retrying on anything other than a username uniqueness conflict.
		if !strings.Contains(insertErr.Error(), "Users.username") {
			return 0, friendlyDuplicateErr(insertErr)
		}
	}
	return 0, fmt.Errorf("could not generate a unique username for OAuth user")
}

func oauthUsernameBase(u *User) string {
	if u == nil {
		return ""
	}

	if u.Email != "" {
		return u.Email
	}

	if usernameBase := sanitize(u.Username); usernameBase != "" {
		return usernameBase
	}

	return ""
}

// friendlyDuplicateErr converts a raw SQLite unique constraint error to a user-friendly error.
func friendlyDuplicateErr(err error) error {
	msg := err.Error()
	if strings.Contains(msg, "Users.email") {
		return ErrEmailTaken
	}
	if strings.Contains(msg, "Users.username") {
		return ErrUsernameTaken
	}
	return ErrDuplicate
}

// sanitize keeps only letters, digits, underscores and hyphens (max 30 chars).
func sanitize(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('_')
		}
		if b.Len() == 30 {
			break
		}
	}
	return b.String()
}
