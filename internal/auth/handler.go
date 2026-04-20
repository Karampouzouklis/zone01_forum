package auth

import (
	"errors"
	"net/http"
	"strings"

	"forum/internal/templates"
	"forum/internal/user"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterGet renders the registration form.
func (h *Handler) RegisterGet(w http.ResponseWriter, r *http.Request) {
	templates.Render(w, http.StatusOK, "register.html", nil)
}

// RegisterPost handles form submission for new user registration.
func (h *Handler) RegisterPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	username  := strings.TrimSpace(r.FormValue("username"))
	email     := strings.TrimSpace(r.FormValue("email"))
	password  := r.FormValue("password")
	firstname := strings.TrimSpace(r.FormValue("firstname"))
	lastname  := strings.TrimSpace(r.FormValue("lastname"))

	if username == "" || email == "" || password == "" {
		renderForm(w, "register.html", "Username, email and password are required", username, email)
		return
	}

	if len(password) < 6 {
		renderForm(w, "register.html", "Password must be at least 6 characters", username, email)
		return
	}

	_, err := h.service.Register(username, email, password, firstname, lastname)
	if err != nil {
		msg := err.Error()
		if errors.Is(err, user.ErrEmailTaken) {
			msg = "This email is already registered"
		} else if errors.Is(err, user.ErrUsernameTaken) {
			msg = "This username is already taken"
		}
		renderForm(w, "register.html", msg, username, email)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// LoginGet renders the login form.
func (h *Handler) LoginGet(w http.ResponseWriter, r *http.Request) {
	templates.Render(w, http.StatusOK, "login.html", nil)
}

// LoginPost handles login form submission.
func (h *Handler) LoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	email    := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if email == "" || password == "" {
		renderForm(w, "login.html", "Email and password are required", "", email)
		return
	}

	sess, err := h.service.Login(email, password)
	if errors.Is(err, ErrInvalidCredentials) {
		renderForm(w, "login.html", "Invalid email or password", "", email)
		return
	}
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "login failed")
		return
	}

	SetCookie(w, sess.Token, sess.ExpiresAt)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout clears the session and redirects to home.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token, err := TokenFromRequest(r)
	if err == nil {
		_ = h.service.Logout(token)
	}
	ClearCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// renderForm re-renders a form page with an error message.
func renderForm(w http.ResponseWriter, page, errMsg, username, email string) {
	templates.Render(w, http.StatusUnprocessableEntity, page, map[string]any{
		"Error":    errMsg,
		"Username": username,
		"Email":    email,
	})
}
