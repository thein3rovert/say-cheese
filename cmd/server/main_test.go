package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/thein3rovert/gallery/internal/auth"
	"github.com/thein3rovert/gallery/internal/handler"
	"github.com/thein3rovert/gallery/internal/service"
	"github.com/thein3rovert/gallery/internal/store"
)

func TestScanPhotosGeneratesThumbnailsAndCleansOrphans(t *testing.T) {
	dataDir := t.TempDir()
	photosDir := filepath.Join(dataDir, "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Write a valid JPEG into photosDir
	photoPath := filepath.Join(photosDir, "1779_boxhill-hike.jpg")
	f, err := os.Create(photoPath)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	img.Set(10, 10, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	if err := jpeg.Encode(f, img, nil); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	sqlStore, err := store.NewSQLiteStore(filepath.Join(dataDir, "gallery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlStore.Close()
	ps := store.NewPhotoStore(sqlStore.DB())

	// First scan registers photo and creates thumbnail
	scanPhotos(ps, dataDir, photosDir)

	photos, err := ps.ListPhotos()
	if err != nil {
		t.Fatal(err)
	}
	if len(photos) != 1 {
		t.Fatalf("expected 1 registered photo, got %d", len(photos))
	}
	if photos[0].ThumbnailPath == "" || photos[0].PreviewPath == "" || photos[0].BlurDataURL == "" {
		t.Fatalf("expected thumbnail_path, preview_path, and blur_data_url to be populated by scanPhotos")
	}
	thumbFull := filepath.Join(dataDir, photos[0].ThumbnailPath)
	previewFull := filepath.Join(dataDir, photos[0].PreviewPath)
	if _, err := os.Stat(thumbFull); err != nil {
		t.Fatalf("expected thumbnail file at %s, stat err=%v", thumbFull, err)
	}
	if _, err := os.Stat(previewFull); err != nil {
		t.Fatalf("expected preview file at %s, stat err=%v", previewFull, err)
	}

	// Remove original photo from disk and re-scan: orphan DB row, thumbnail & preview should be removed
	if err := os.Remove(photoPath); err != nil {
		t.Fatal(err)
	}
	scanPhotos(ps, dataDir, photosDir)

	photosAfter, err := ps.ListPhotos()
	if err != nil {
		t.Fatal(err)
	}
	if len(photosAfter) != 0 {
		t.Fatalf("expected 0 photos after orphan cleanup, got %d", len(photosAfter))
	}
	if _, err := os.Stat(thumbFull); !os.IsNotExist(err) {
		t.Fatalf("expected orphaned thumbnail to be deleted, stat err=%v", err)
	}
	if _, err := os.Stat(previewFull); !os.IsNotExist(err) {
		t.Fatalf("expected orphaned preview to be deleted, stat err=%v", err)
	}
}

func TestMuxProtectsMutatingRoutesWithAuth(t *testing.T) {
	dataDir := t.TempDir()
	photosDir := filepath.Join(dataDir, "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}
	sqlStore, err := store.NewSQLiteStore(filepath.Join(dataDir, "gallery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlStore.Close()

	ps := store.NewPhotoStore(sqlStore.DB())
	svc := service.NewPhotoService(ps)
	h := handler.NewPhotoHandler(svc, dataDir)
	authMgr, err := auth.NewManager(auth.Config{
		AdminPassword: "secret",
		APIToken:      "token-xyz",
	})
	if err != nil {
		t.Fatal(err)
	}

	mux := buildMux(h, authMgr, photosDir, t.TempDir())

	// Public GET /api/photos works without auth
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/photos", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/photos, got %d", rec.Code)
	}

	// Mutating endpoints reject unauthenticated requests with 401
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/photos/upload"},
		{http.MethodPut, "/api/photos/abc"},
		{http.MethodDelete, "/api/photos/abc"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(`{}`)))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without auth: expected 401, got %d", tc.method, tc.path, rec.Code)
		}
	}

	// Bearer token passes auth middleware on PUT /api/photos/abc (reaching 404 not found)
	req := httptest.NewRequest(http.MethodPut, "/api/photos/abc", bytes.NewBufferString(`{}`))
	req.Header.Set("Authorization", "Bearer token-xyz")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected Bearer token to pass auth (404 not found), got %d", rec.Code)
	}
}

func TestPhotosCacheControlAndRSSFeed(t *testing.T) {
	dataDir := t.TempDir()
	photosDir := filepath.Join(dataDir, "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(photosDir, "1779_sample.jpg"), []byte("img"), 0644); err != nil {
		t.Fatal(err)
	}

	sqlStore, err := store.NewSQLiteStore(filepath.Join(dataDir, "gallery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlStore.Close()
	ps := store.NewPhotoStore(sqlStore.DB())
	scanPhotos(ps, dataDir, photosDir)

	svc := service.NewPhotoService(ps)
	h := handler.NewPhotoHandler(svc, dataDir)
	authMgr, err := auth.NewManager(auth.Config{})
	if err != nil {
		t.Fatal(err)
	}
	mux := buildMux(h, authMgr, photosDir, t.TempDir())

	// /photos/ returns immutable Cache-Control
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/photos/1779_sample.jpg", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for photo file, got %d", rec.Code)
	}
	cc := rec.Header().Get("Cache-Control")
	if cc != "public, max-age=31536000, immutable" {
		t.Errorf("expected immutable Cache-Control, got %q", cc)
	}

	// /rss.xml returns valid RSS XML containing the photo
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rss.xml", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /rss.xml, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/rss+xml; charset=utf-8" {
		t.Errorf("unexpected RSS Content-Type: %q", ct)
	}
	body := rec.Body.String()
	if !bytes.Contains([]byte(body), []byte("<rss version=\"2.0\">")) || !bytes.Contains([]byte(body), []byte("1779_sample.jpg")) {
		t.Errorf("unexpected RSS XML body: %s", body)
	}
}
