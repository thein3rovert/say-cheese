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
	"strings"
	"testing"

	"github.com/thein3rovert/gallery/internal/auth"
	"github.com/thein3rovert/gallery/internal/handler"
	"github.com/thein3rovert/gallery/internal/service"
	"github.com/thein3rovert/gallery/internal/store"
)

func TestCheeseCLIEndToEnd(t *testing.T) {
	dataDir := t.TempDir()
	sqlStore, err := store.NewSQLiteStore(filepath.Join(dataDir, "gallery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlStore.Close()

	ps := store.NewPhotoStore(sqlStore.DB())
	svc := service.NewPhotoService(ps)
	h := handler.NewPhotoHandler(svc, dataDir)
	authMgr, err := auth.NewManager(auth.Config{APIToken: "test-token"})
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/photos", h.ListPhotos)
	mux.HandleFunc("GET /api/photos/search", h.SearchPhotos)
	mux.HandleFunc("GET /api/photos/{id}", h.GetPhoto)
	mux.HandleFunc("GET /api/tags", h.ListTags)
	mux.HandleFunc("POST /api/photos/upload", authMgr.RequireAdmin(h.UploadPhoto))
	mux.HandleFunc("PUT /api/photos/{id}", authMgr.RequireAdmin(h.UpdatePhoto))
	mux.HandleFunc("DELETE /api/photos/{id}", authMgr.RequireAdmin(h.DeletePhoto))

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Create a sample JPEG on disk
	imgPath := filepath.Join(t.TempDir(), "hike.jpg")
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 900, 600))
	img.Set(1, 1, color.RGBA{R: 100, G: 150, B: 200, A: 255})
	if err := jpeg.Encode(f, img, nil); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	var out, errOut bytes.Buffer
	cli := &client{
		baseURL: srv.URL,
		token:   "test-token",
		http:    srv.Client(),
		out:     &out,
		errOut:  &errOut,
	}

	// 1. Upload with metadata & tags
	if err := cli.run([]string{"upload", "--location", "Box Hill, UK", "--tags", "hike,fujifilm", "--caption", "Morning Trail", imgPath}); err != nil {
		t.Fatalf("cli upload: %v", err)
	}
	if !strings.Contains(out.String(), "(900x600)") {
		t.Fatalf("expected dimensions in upload output, got: %s", out.String())
	}

	// Extract uploaded ID
	photos, err := ps.ListPhotos()
	if err != nil || len(photos) != 1 {
		t.Fatalf("expected 1 photo in DB, got %d, err=%v", len(photos), err)
	}
	id := photos[0].ID
	if photos[0].Location != "Box Hill, UK" || len(photos[0].Tags) != 2 {
		t.Errorf("unexpected uploaded photo metadata: %+v", photos[0])
	}

	// 2. List
	out.Reset()
	if err := cli.run([]string{"list"}); err != nil {
		t.Fatalf("cli list: %v", err)
	}
	if !strings.Contains(out.String(), "Morning Trail") || !strings.Contains(out.String(), "fujifilm,hike") {
		t.Errorf("unexpected list output:\n%s", out.String())
	}

	// 3. Update caption & tags while preserving location
	out.Reset()
	if err := cli.run([]string{"update", id, "--caption", "Golden Trail", "--tags", "nature"}); err != nil {
		t.Fatalf("cli update: %v", err)
	}
	updated, err := ps.GetPhotoByID(id)
	if err != nil || updated == nil {
		t.Fatal(err)
	}
	if updated.Caption != "Golden Trail" || updated.Location != "Box Hill, UK" || len(updated.Tags) != 1 || updated.Tags[0].Name != "nature" {
		t.Errorf("unexpected updated photo: %+v", updated)
	}

	// 4. Delete
	out.Reset()
	if err := cli.run([]string{"delete", id}); err != nil {
		t.Fatalf("cli delete: %v", err)
	}
	remaining, err := ps.ListPhotos()
	if err != nil || len(remaining) != 0 {
		t.Fatalf("expected 0 photos after delete, got %d", len(remaining))
	}
}
