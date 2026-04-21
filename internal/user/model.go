package user

import "time"

const (
	RoleGuest     = "guest"
	RoleUser      = "user"
	RoleModerator = "moderator"
	RoleAdmin     = "admin"
)

type User struct {
	ID         int64
	Username   string
	Email      string
	Password   string
	Firstname  string
	Lastname   string
	Provider   string
	ProviderID string
	Role       string
}

func (u *User) IsModerator() bool { return u.Role == RoleModerator || u.Role == RoleAdmin }
func (u *User) IsAdmin() bool     { return u.Role == RoleAdmin }

type Session struct {
	ID        int64
	UserID    int64
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}
