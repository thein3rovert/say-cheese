package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "say_cheese_session"
	sessionDuration   = 7 * 24 * time.Hour
)

// Config configures admin password login, session signing, and Bearer API tokens.
type Config struct {
	AdminPassword string
	APIToken      string
	SessionSecret string
}

// Manager handles session cookie creation/verification, Bearer auth, and auth endpoints.
type Manager struct {
	adminPassword []byte
	apiToken      []byte
	secret        []byte
	now           func() time.Time
}

// NewManager creates an auth Manager. If SessionSecret is empty, a random 32-byte key is generated.
func NewManager(cfg Config) (*Manager, error) {
	var secret []byte
	if cfg.SessionSecret != "" {
		secret = []byte(cfg.SessionSecret)
	} else {
		secret = make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return nil, err
		}
	}

	return &Manager{
		adminPassword: []byte(cfg.AdminPassword),
		apiToken:      []byte(cfg.APIToken),
		secret:        secret,
		now:           time.Now,
	}, nil
}

// IsPasswordConfigured reports whether ADMIN_PASSWORD is set.
func (m *Manager) IsPasswordConfigured() bool {
	return len(m.adminPassword) > 0
}

// IsTokenConfigured reports whether ADMIN_API_TOKEN is set.
func (m *Manager) IsTokenConfigured() bool {
	return len(m.apiToken) > 0
}

func (m *Manager) sign(payload string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (m *Manager) createSessionValue() string {
	exp := strconv.FormatInt(m.now().Add(sessionDuration).Unix(), 10)
	payload := base64.RawURLEncoding.EncodeToString([]byte(exp))
	return payload + "." + m.sign(payload)
}

func (m *Manager) verifySessionValue(val string) bool {
	parts := strings.Split(val, ".")
	if len(parts) != 2 {
		return false
	}
	payload, sig := parts[0], parts[1]
	expectedSig := m.sign(payload)
	if subtle.ConstantTimeCompare([]byte(sig), []byte(expectedSig)) != 1 {
		return false
	}
	expBytes, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return false
	}
	expUnix, err := strconv.ParseInt(string(expBytes), 10, 64)
	if err != nil {
		return false
	}
	return m.now().Unix() < expUnix
}

// IsAuthenticated checks either Authorization: Bearer <token> or the signed session cookie.
func (m *Manager) IsAuthenticated(r *http.Request) bool {
	if len(m.apiToken) > 0 {
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if subtle.ConstantTimeCompare([]byte(token), m.apiToken) == 1 {
				return true
			}
		}
	}

	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	return m.verifySessionValue(cookie.Value)
}

// RequireAdmin rejects unauthenticated requests with 401 Unauthorized.
func (m *Manager) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !m.IsAuthenticated(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func isSecureRequest(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// HandleLogin validates the admin password and issues a signed HttpOnly session cookie.
func (m *Manager) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if !m.IsPasswordConfigured() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "admin login is not configured (set ADMIN_PASSWORD)",
		})
		return
	}

	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if subtle.ConstantTimeCompare([]byte(body.Password), m.adminPassword) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid password"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    m.createSessionValue(),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureRequest(r),
		MaxAge:   int(sessionDuration.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

// HandleLogout clears the session cookie.
func (m *Manager) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureRequest(r),
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

// HandleMe returns current authentication and configuration status.
func (m *Manager) HandleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{
		"authenticated": m.IsAuthenticated(r),
		"configured":    m.IsPasswordConfigured(),
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"failed to encode JSON"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(payload, '\n'))
}
