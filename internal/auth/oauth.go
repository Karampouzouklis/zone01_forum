package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gofrs/uuid/v5"

	"forum/internal/user"
)

var ErrOAuthDisabled = errors.New("oauth provider is not configured")

// oauthConfig holds the settings for one OAuth2 provider.
type oauthConfig struct {
	clientID     string
	clientSecret string
	authURL      string
	tokenURL     string
	userInfoURL  string
	scopes       []string
	redirectURL  string
}

// OAuthService implements the OAuth2 authorization-code flow for Google and GitHub.
type OAuthService struct {
	google   oauthConfig
	github   oauthConfig
	users    *user.Repository
	sessions *SessionRepository
}

func NewOAuthService(
	googleID, googleSecret,
	githubID, githubSecret,
	baseURL string,
	users *user.Repository,
	sessions *SessionRepository,
) *OAuthService {
	return &OAuthService{
		google: oauthConfig{
			clientID:     googleID,
			clientSecret: googleSecret,
			authURL:      "https://accounts.google.com/o/oauth2/v2/auth",
			tokenURL:     "https://oauth2.googleapis.com/token",
			userInfoURL:  "https://www.googleapis.com/oauth2/v2/userinfo",
			scopes:       []string{"openid", "email", "profile"},
			redirectURL:  baseURL + "/auth/google/callback",
		},
		github: oauthConfig{
			clientID:     githubID,
			clientSecret: githubSecret,
			authURL:      "https://github.com/login/oauth/authorize",
			tokenURL:     "https://github.com/login/oauth/access_token",
			userInfoURL:  "https://api.github.com/user",
			scopes:       []string{"read:user", "user:email"},
			redirectURL:  baseURL + "/auth/github/callback",
		},
		users:    users,
		sessions: sessions,
	}
}

func (s *OAuthService) GoogleEnabled() bool {
	return s.google.clientID != "" && s.google.clientSecret != ""
}

func (s *OAuthService) GitHubEnabled() bool {
	return s.github.clientID != "" && s.github.clientSecret != ""
}

// GoogleAuthURL builds the Google authorization URL and sets the CSRF state cookie.
func (s *OAuthService) GoogleAuthURL(w http.ResponseWriter) string {
	if !s.GoogleEnabled() {
		return ""
	}
	return buildAuthURL(w, s.google)
}

// GitHubAuthURL builds the GitHub authorization URL and sets the CSRF state cookie.
func (s *OAuthService) GitHubAuthURL(w http.ResponseWriter) string {
	if !s.GitHubEnabled() {
		return ""
	}
	return buildAuthURL(w, s.github)
}

// HandleGoogle exchanges the callback code for a session.
func (s *OAuthService) HandleGoogle(code string) (*user.Session, error) {
	if !s.GoogleEnabled() {
		return nil, ErrOAuthDisabled
	}
	token, err := exchangeCode(s.google, code)
	if err != nil {
		return nil, fmt.Errorf("google token exchange: %w", err)
	}

	info, err := fetchJSON(token, s.google.userInfoURL)
	if err != nil {
		return nil, fmt.Errorf("google userinfo: %w", err)
	}

	providerID := stringVal(info, "id")
	email := stringVal(info, "email")
	name := stringVal(info, "given_name")
	if name == "" {
		name = stringVal(info, "name")
	}

	return s.upsertSession(&user.User{
		Provider:   "google",
		ProviderID: providerID,
		Email:      email,
		Username:   name,
	})
}

// HandleGitHub exchanges the callback code for a session.
// New users are created automatically using their GitHub login and email.
func (s *OAuthService) HandleGitHub(code string) (*user.Session, error) {
	if !s.GitHubEnabled() {
		return nil, ErrOAuthDisabled
	}
	token, err := exchangeCode(s.github, code)
	if err != nil {
		return nil, fmt.Errorf("github token exchange: %w", err)
	}

	info, err := fetchJSON(token, s.github.userInfoURL)
	if err != nil {
		return nil, fmt.Errorf("github userinfo: %w", err)
	}

	providerID := numberToString(info["id"])
	login := stringVal(info, "login")
	email := stringVal(info, "email")
	if email == "" {
		email = fetchGitHubPrimaryEmail(token)
	}

	return s.upsertSession(&user.User{
		Provider:   "github",
		ProviderID: providerID,
		Email:      email,
		Username:   login,
	})
}

// upsertSession finds-or-creates the OAuth user and issues a session.
func (s *OAuthService) upsertSession(u *user.User) (*user.Session, error) {
	id, err := s.users.FindOrCreateOAuth(u)
	if err != nil {
		return nil, err
	}
	return s.sessions.Create(id)
}

// ── state cookie ─────────────────────────────────────────────────────────────

const oauthStateCookie = "oauth_state"

// setStateCookie generates a random state value, stores it in a short-lived
// cookie and returns the value so it can be embedded in the authorization URL.
func setStateCookie(w http.ResponseWriter) string {
	id, _ := uuid.NewV4()
	state := id.String()
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     "/",
		MaxAge:   600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return state
}

// VerifyState checks the callback state parameter against the state cookie.
func VerifyState(r *http.Request, state string) bool {
	c, err := r.Cookie(oauthStateCookie)
	return err == nil && c.Value != "" && c.Value == state
}

// ClearStateCookie removes the state cookie.
func ClearStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:   oauthStateCookie,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func buildAuthURL(w http.ResponseWriter, cfg oauthConfig) string {
	state := setStateCookie(w)
	params := url.Values{
		"client_id":     {cfg.clientID},
		"redirect_uri":  {cfg.redirectURL},
		"response_type": {"code"},
		"scope":         {strings.Join(cfg.scopes, " ")},
		"state":         {state},
	}
	return cfg.authURL + "?" + params.Encode()
}

// exchangeCode performs the token endpoint POST and returns the access token.
func exchangeCode(cfg oauthConfig, code string) (string, error) {
	params := url.Values{
		"client_id":     {cfg.clientID},
		"client_secret": {cfg.clientSecret},
		"code":          {code},
		"redirect_uri":  {cfg.redirectURL},
		"grant_type":    {"authorization_code"},
	}

	req, err := http.NewRequest(http.MethodPost, cfg.tokenURL, strings.NewReader(params.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]any
	if err = json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parse token response: %w", err)
	}

	token, ok := result["access_token"].(string)
	if !ok || token == "" {
		return "", fmt.Errorf("no access_token in response: %s", body)
	}
	return token, nil
}

// fetchJSON makes a Bearer-authenticated GET and decodes JSON into a map.
func fetchJSON(accessToken, endpoint string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var info map[string]any
	if err = json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return info, nil
}

// fetchGitHubPrimaryEmail fetches the verified primary email for GitHub users
// whose public email is not set.
func fetchGitHubPrimaryEmail(token string) string {
	req, _ := http.NewRequest(http.MethodGet, "https://api.github.com/user/emails", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var emails []map[string]any
	if err = json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return ""
	}
	for _, e := range emails {
		if primary, _ := e["primary"].(bool); primary {
			if email, _ := e["email"].(string); email != "" {
				return email
			}
		}
	}
	return ""
}

func stringVal(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

// numberToString converts a JSON number (float64 after unmarshal) to its integer string.
func numberToString(v any) string {
	switch val := v.(type) {
	case float64:
		return fmt.Sprintf("%d", int64(val))
	case string:
		return val
	default:
		return fmt.Sprintf("%v", v)
	}
}
