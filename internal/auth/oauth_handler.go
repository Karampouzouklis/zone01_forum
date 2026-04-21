package auth

import (
	"net/http"

	"forum/internal/templates"
)

// OAuthHandler handles the OAuth2 login and callback routes.
type OAuthHandler struct {
	service *OAuthService
}

func NewOAuthHandler(service *OAuthService) *OAuthHandler {
	return &OAuthHandler{service: service}
}

// GoogleLogin redirects the user to Google's consent screen.
func (h *OAuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	if !h.service.GoogleEnabled() {
		templates.RenderError(w, http.StatusNotFound, "Google login is not configured")
		return
	}
	http.Redirect(w, r, h.service.GoogleAuthURL(w), http.StatusTemporaryRedirect)
}

// GoogleCallback handles Google's redirect back to the app.
func (h *OAuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	if !h.service.GoogleEnabled() {
		templates.RenderError(w, http.StatusNotFound, "Google login is not configured")
		return
	}
	if !VerifyState(r, r.URL.Query().Get("state")) {
		templates.RenderError(w, http.StatusBadRequest, "invalid OAuth state")
		return
	}
	ClearStateCookie(w)

	code := r.URL.Query().Get("code")
	if code == "" {
		templates.RenderError(w, http.StatusBadRequest, "missing authorization code")
		return
	}

	sess, err := h.service.HandleGoogle(code)
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "Google login failed: "+err.Error())
		return
	}

	SetCookie(w, sess.Token, sess.ExpiresAt)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// GitHubLogin redirects the user to GitHub's consent screen.
func (h *OAuthHandler) GitHubLogin(w http.ResponseWriter, r *http.Request) {
	if !h.service.GitHubEnabled() {
		templates.RenderError(w, http.StatusNotFound, "GitHub login is not configured")
		return
	}
	http.Redirect(w, r, h.service.GitHubAuthURL(w), http.StatusTemporaryRedirect)
}

// GitHubCallback handles GitHub's redirect back to the app.
// Both new and existing users are logged in immediately using their GitHub profile.
func (h *OAuthHandler) GitHubCallback(w http.ResponseWriter, r *http.Request) {
	if !h.service.GitHubEnabled() {
		templates.RenderError(w, http.StatusNotFound, "GitHub login is not configured")
		return
	}
	if !VerifyState(r, r.URL.Query().Get("state")) {
		templates.RenderError(w, http.StatusBadRequest, "invalid OAuth state")
		return
	}
	ClearStateCookie(w)

	code := r.URL.Query().Get("code")
	if code == "" {
		templates.RenderError(w, http.StatusBadRequest, "missing authorization code")
		return
	}

	sess, err := h.service.HandleGitHub(code)
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "GitHub login failed: "+err.Error())
		return
	}

	SetCookie(w, sess.Token, sess.ExpiresAt)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
