package auth

import (
	"context"
	"net/http"

	"forum/internal/user"
)

type contextKey string

const userContextKey contextKey = "user"

// RequireAuth redirects to /login if the user is not authenticated.
func (s *Service) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if GetUserFromContext(r) == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

// LoadUser injects the authenticated user (if any) into the request context.
// Always call this on every route so templates know if the user is logged in.
func (s *Service) LoadUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := TokenFromRequest(r)
		if err == nil {
			u, err := s.GetUserFromToken(token)
			if err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userContextKey, u))
			} else if shouldRedirectToLogin(r, err) {
				ClearCookie(w)
				SetFlashMessage(w, "Your session ended because you logged in from another browser.")
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// GetUserFromContext returns the logged-in user or nil.
func GetUserFromContext(r *http.Request) *user.User {
	u, _ := r.Context().Value(userContextKey).(*user.User)
	return u
}

func shouldRedirectToLogin(r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	if r.Method != http.MethodGet {
		return false
	}
	if r.URL.Path == "/login" {
		return false
	}
	return err == ErrSessionNotFound || err == ErrSessionExpired
}
