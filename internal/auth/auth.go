package auth

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"forum/internal/user"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type Service struct {
	users    *user.Repository
	sessions *SessionRepository
}

func NewService(users *user.Repository, sessions *SessionRepository) *Service {
	return &Service{users: users, sessions: sessions}
}

// Register creates a new user with a hashed password.
func (s *Service) Register(username, email, password, firstname, lastname string) (*user.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &user.User{
		Username:  username,
		Email:     email,
		Password:  string(hash),
		Firstname: firstname,
		Lastname:  lastname,
	}

	id, err := s.users.Create(u)
	if err != nil {
		return nil, err // ErrDuplicate already wrapped in repository
	}

	u.ID = id
	u.Password = "" // never return hash
	return u, nil
}

// Login verifies credentials and returns a new session.
func (s *Service) Login(email, password string) (*user.Session, error) {
	u, err := s.users.GetByEmail(email)
	if errors.Is(err, user.ErrNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.sessions.Create(u.ID)
}

// Logout deletes the session.
func (s *Service) Logout(token string) error {
	return s.sessions.Delete(token)
}

// GetUserFromToken returns the user associated with a session token.
func (s *Service) GetUserFromToken(token string) (*user.User, error) {
	sess, err := s.sessions.GetByToken(token)
	if err != nil {
		return nil, err
	}
	return s.users.GetByID(sess.UserID)
}
