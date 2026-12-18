package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthCookieLoginLogoutAndExpiry(t *testing.T) {
	now := time.Unix(1700000000, 0)
	mgr, err := NewManager(Config{
		AdminPassword: "super-secret-password",
		SessionSecret: "test-signing-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	mgr.now = func() time.Time { return now }

	protected := mgr.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Unauthenticated request rejected with 401
	rec := httptest.NewRecorder()
	protected(rec, httptest.NewRequest(http.MethodDelete, "/api/photos/123", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// Wrong password rejected with 401
	rec = httptest.NewRecorder()
	mgr.HandleLogin(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"password":"wrong"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", rec.Code)
	}

	// Correct password issues HttpOnly cookie
	rec = httptest.NewRecorder()
	mgr.HandleLogin(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"password":"super-secret-password"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 session cookie, got %d", len(cookies))
	}
	sessionCookie := cookies[0]
	if !sessionCookie.HttpOnly {
		t.Errorf("expected session cookie to be HttpOnly")
	}

	// Valid cookie accesses protected route
	req := httptest.NewRequest(http.MethodDelete, "/api/photos/123", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	protected(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid cookie, got %d", rec.Code)
	}

	// Tampered cookie rejected
	tampered := *sessionCookie
	tampered.Value += "tampered"
	req = httptest.NewRequest(http.MethodDelete, "/api/photos/123", nil)
	req.AddCookie(&tampered)
	rec = httptest.NewRecorder()
	protected(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with tampered cookie, got %d", rec.Code)
	}

	// Expired cookie rejected
	now = now.Add(sessionDuration + time.Second)
	req = httptest.NewRequest(http.MethodDelete, "/api/photos/123", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	protected(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with expired cookie, got %d", rec.Code)
	}

	// Logout clears cookie
	rec = httptest.NewRecorder()
	mgr.HandleLogout(rec, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", rec.Code)
	}
	if got := rec.Result().Cookies(); len(got) != 1 || got[0].MaxAge >= 0 {
		t.Errorf("expected logout to clear cookie with MaxAge < 0, got %+v", got)
	}
}

func TestAuthBearerTokenAndHandleMe(t *testing.T) {
	mgr, err := NewManager(Config{
		APIToken: "cli-bearer-token-123",
	})
	if err != nil {
		t.Fatal(err)
	}

	protected := mgr.RequireAdmin(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Correct Bearer token passes
	req := httptest.NewRequest(http.MethodPost, "/api/photos/upload", nil)
	req.Header.Set("Authorization", "Bearer cli-bearer-token-123")
	rec := httptest.NewRecorder()
	protected(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid Bearer token, got %d", rec.Code)
	}

	// Wrong Bearer token fails
	req = httptest.NewRequest(http.MethodPost, "/api/photos/upload", nil)
	req.Header.Set("Authorization", "Bearer wrong-token")
	rec = httptest.NewRecorder()
	protected(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong Bearer token, got %d", rec.Code)
	}

	// HandleMe reflects configured=false when ADMIN_PASSWORD is empty
	rec = httptest.NewRecorder()
	mgr.HandleMe(rec, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))
	var me map[string]bool
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me["authenticated"] || me["configured"] {
		t.Errorf("expected authenticated=false, configured=false, got %+v", me)
	}
}
