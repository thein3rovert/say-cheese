package handler

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/thein3rovert/gallery/internal/model"
	"github.com/thein3rovert/gallery/internal/service"
	"github.com/thein3rovert/gallery/internal/store"
)

func TestDeletePhotoRemovesOriginalAndThumbnail(t *testing.T) {
	dataDir := t.TempDir()
	photosDir := filepath.Join(dataDir, "photos")
	thumbsDir := filepath.Join(photosDir, "thumbs")
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		t.Fatal(err)
	}

	sqlStore, err := store.NewSQLiteStore(filepath.Join(dataDir, "gallery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlStore.Close()

	ps := store.NewPhotoStore(sqlStore.DB())
	svc := service.NewPhotoService(ps)
	h := NewPhotoHandler(svc, dataDir)

	origPath := filepath.Join(photosDir, "123_test.jpg")
	thumbPath := filepath.Join(thumbsDir, "123_test.jpg")
	if err := os.WriteFile(origPath, []byte("orig"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(thumbPath, []byte("thumb"), 0644); err != nil {
		t.Fatal(err)
	}

	p := &model.Photo{
		Filename:      "test.jpg",
		Path:          filepath.Join("photos", "123_test.jpg"),
		ThumbnailPath: filepath.Join("photos", "thumbs", "123_test.jpg"),
	}
	if err := ps.SavePhoto(p); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/photos/{id}", h.DeletePhoto)

	req := httptest.NewRequest(http.MethodDelete, "/api/photos/"+p.ID, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(origPath); !os.IsNotExist(err) {
		t.Errorf("expected original photo to be removed, stat err=%v", err)
	}
	if _, err := os.Stat(thumbPath); !os.IsNotExist(err) {
		t.Errorf("expected thumbnail to be removed, stat err=%v", err)
	}
}

type failingSaveStore struct {
	store.Store
}

func (f failingSaveStore) SavePhoto(*model.Photo) error {
	return errors.New("simulated db failure")
}

func TestUploadPhotoCleansUpFilesOnDBError(t *testing.T) {
	dataDir := t.TempDir()
	svc := service.NewPhotoService(failingSaveStore{})
	h := NewPhotoHandler(svc, dataDir)

	// Build a valid JPEG upload
	var imgBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := jpeg.Encode(&imgBuf, img, nil); err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("photo", "fail.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(imgBuf.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/photos/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	h.UploadPhoto(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}

	// Verify neither original photo nor thumbnail remains
	photosDir := filepath.Join(dataDir, "photos")
	entries, err := os.ReadDir(photosDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			t.Errorf("expected failed upload file %q to be cleaned up", e.Name())
		}
	}
	thumbEntries, err := os.ReadDir(filepath.Join(photosDir, "thumbs"))
	if err == nil && len(thumbEntries) > 0 {
		t.Errorf("expected failed upload thumbnail to be cleaned up, found %d files", len(thumbEntries))
	}
}

func TestRespondJSONMarshalErrorDoesNotDoubleWriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	// Channels cannot be JSON-marshaled
	respondJSON(rec, http.StatusOK, make(chan int))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on marshal failure, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected application/json, got %q", rec.Header().Get("Content-Type"))
	}
}
