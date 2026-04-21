package user_test

import (
	"testing"

	"forum/internal/user"
)

func TestIsModerator(t *testing.T) {
	cases := []struct {
		role string
		want bool
	}{
		{user.RoleGuest, false},
		{user.RoleUser, false},
		{user.RoleModerator, true},
		{user.RoleAdmin, true},
	}
	for _, tc := range cases {
		u := &user.User{Role: tc.role}
		if got := u.IsModerator(); got != tc.want {
			t.Errorf("IsModerator(%q) = %v, want %v", tc.role, got, tc.want)
		}
	}
}

func TestIsAdmin(t *testing.T) {
	cases := []struct {
		role string
		want bool
	}{
		{user.RoleGuest, false},
		{user.RoleUser, false},
		{user.RoleModerator, false},
		{user.RoleAdmin, true},
	}
	for _, tc := range cases {
		u := &user.User{Role: tc.role}
		if got := u.IsAdmin(); got != tc.want {
			t.Errorf("IsAdmin(%q) = %v, want %v", tc.role, got, tc.want)
		}
	}
}
