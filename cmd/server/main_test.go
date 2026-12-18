package main

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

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
	if photos[0].ThumbnailPath == "" {
		t.Fatalf("expected thumbnail_path to be populated by scanPhotos")
	}
	thumbFull := filepath.Join(dataDir, photos[0].ThumbnailPath)
	if _, err := os.Stat(thumbFull); err != nil {
		t.Fatalf("expected thumbnail file at %s, stat err=%v", thumbFull, err)
	}

	// Remove original photo from disk and re-scan: orphan DB row & thumbnail should be removed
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
}
