package auth

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists   = errors.New("username already exists")
	ErrInvalidCreds = errors.New("invalid username or password")
)

type User struct {
	ID        int
	Username  string
	Email     string
	Firstname string
	Lastname  string
}

func Register(db *sql.DB, username, password, email, firstname, lastname string) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrUserExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		"INSERT INTO users (username, password, email, firstname, lastsname) VALUES (?, ?, ?, ?, ?)",
		username, string(hash), email, firstname, lastname,
	)
	return err
}

func Login(db *sql.DB, username, password string) (*User, error) {
	var user User
	var hash string

	err := db.QueryRow(
		"SELECT id, username, password, email, firstname, lastsname FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &hash, &user.Email, &user.Firstname, &user.Lastname)
	if err == sql.ErrNoRows {
		return nil, ErrInvalidCreds
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, ErrInvalidCreds
	}

	return &user, nil
}
