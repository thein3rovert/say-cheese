package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSHeaders(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := CORSWithOrigins([]string{"http://localhost:5173", "https://photos.example.com"}, okHandler)

	// Allowed origin gets CORS + credentials + Vary: Origin
	req := httptest.NewRequest(http.MethodGet, "/api/photos", nil)
	req.Header.Set("Origin", "https://photos.example.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("Vary") != "Origin" {
		t.Errorf("expected Vary: Origin, got %q", rec.Header().Get("Vary"))
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://photos.example.com" {
		t.Errorf("unexpected Allow-Origin: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("expected Allow-Credentials=true for allowed origin")
	}

	// Disallowed origin gets NO Allow-Origin and NO Allow-Credentials
	req = httptest.NewRequest(http.MethodGet, "/api/photos", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("Vary") != "Origin" {
		t.Errorf("expected Vary: Origin on disallowed origin")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("expected empty Allow-Origin for disallowed origin, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Errorf("expected empty Allow-Credentials for disallowed origin, got %q", rec.Header().Get("Access-Control-Allow-Credentials"))
	}

	// Disallowed preflight OPTIONS returns 403
	req = httptest.NewRequest(http.MethodOptions, "/api/photos", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 for disallowed preflight, got %d", rec.Code)
	}
}
