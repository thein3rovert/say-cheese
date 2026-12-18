package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/thein3rovert/gallery/internal/model"
)

func openTestStore(t *testing.T) (*SQLiteStore, *PhotoStore) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() {
		_ = s.Close()
	})
	return s, NewPhotoStore(s.DB())
}

func TestSQLitePragmas(t *testing.T) {
	s, _ := openTestStore(t)

	var journalMode string
	if err := s.DB().QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("expected journal_mode=wal, got %q", journalMode)
	}

	var fk int
	if err := s.DB().QueryRow(`PRAGMA foreign_keys;`).Scan(&fk); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Errorf("expected foreign_keys=1, got %d", fk)
	}

	var busyTimeout int
	if err := s.DB().QueryRow(`PRAGMA busy_timeout;`).Scan(&busyTimeout); err != nil {
		t.Fatalf("PRAGMA busy_timeout: %v", err)
	}
	if busyTimeout < 5000 {
		t.Errorf("expected busy_timeout>=5000, got %d", busyTimeout)
	}
}

func TestScanPhotoHandlesAllNullColumns(t *testing.T) {
	s, ps := openTestStore(t)

	// Insert a legacy row where every nullable text column is NULL
	_, err := s.DB().Exec(
		`INSERT INTO photos (id, filename, path, created_at) VALUES (?, ?, ?, ?)`,
		"legacy-1", "old.jpg", "photos/old.jpg", time.Now(),
	)
	if err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	photos, err := ps.ListPhotos()
	if err != nil {
		t.Fatalf("ListPhotos with NULLs failed: %v", err)
	}
	if len(photos) != 1 {
		t.Fatalf("expected 1 photo, got %d", len(photos))
	}
	if photos[0].ID != "legacy-1" || photos[0].Camera != "" || photos[0].Caption != "" {
		t.Errorf("unexpected photo values: %+v", photos[0])
	}

	single, err := ps.GetPhotoByID("legacy-1")
	if err != nil {
		t.Fatalf("GetPhotoByID with NULLs failed: %v", err)
	}
	if single == nil || single.ID != "legacy-1" {
		t.Fatalf("expected legacy-1, got %+v", single)
	}
}

func TestPhotoCRUDAndBatchTags(t *testing.T) {
	_, ps := openTestStore(t)

	// Empty list returns non-nil empty slice
	empty, err := ps.ListPhotos()
	if err != nil {
		t.Fatalf("ListPhotos empty: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("expected non-nil empty slice, got %#v", empty)
	}

	p1 := &model.Photo{
		Filename:      "hike1.jpg",
		Path:          "photos/hike1.jpg",
		ThumbnailPath: "photos/thumbs/hike1.jpg",
		Caption:       "Boxhill Morning",
		Camera:        "FUJIFILM X-E4",
		Location:      "Surrey, UK",
		CreatedAt:     time.Now().Add(-time.Minute),
	}
	p2 := &model.Photo{
		Filename:      "hike2.jpg",
		Path:          "photos/hike2.jpg",
		ThumbnailPath: "photos/thumbs/hike2.jpg",
		Caption:       "Sunset Ridge",
		Camera:        "FUJIFILM X-T5",
		Location:      "London, UK",
		CreatedAt:     time.Now(),
	}
	if err := ps.SavePhoto(p1); err != nil {
		t.Fatalf("SavePhoto p1: %v", err)
	}
	if err := ps.SavePhoto(p2); err != nil {
		t.Fatalf("SavePhoto p2: %v", err)
	}

	tagFuji, err := ps.SaveTag("fujifilm")
	if err != nil {
		t.Fatalf("SaveTag fujifilm: %v", err)
	}
	tagHike, err := ps.SaveTag("hike")
	if err != nil {
		t.Fatalf("SaveTag hike: %v", err)
	}
	if err := ps.AddTagToPhoto(p1.ID, tagFuji); err != nil {
		t.Fatalf("AddTagToPhoto: %v", err)
	}
	if err := ps.AddTagToPhoto(p1.ID, tagHike); err != nil {
		t.Fatalf("AddTagToPhoto: %v", err)
	}
	if err := ps.AddTagToPhoto(p2.ID, tagHike); err != nil {
		t.Fatalf("AddTagToPhoto: %v", err)
	}

	// GetPhotoByID found and not found
	got, err := ps.GetPhotoByID(p1.ID)
	if err != nil {
		t.Fatalf("GetPhotoByID: %v", err)
	}
	if got == nil || len(got.Tags) != 2 {
		t.Fatalf("expected p1 with 2 tags, got %+v", got)
	}

	missing, err := ps.GetPhotoByID("does-not-exist")
	if err != nil {
		t.Fatalf("GetPhotoByID missing: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil for missing photo, got %+v", missing)
	}

	// ListPhotos loads tags consistently
	listed, err := ps.ListPhotos()
	if err != nil {
		t.Fatalf("ListPhotos: %v", err)
	}
	if len(listed) != 2 {
		t.Fatalf("expected 2 photos, got %d", len(listed))
	}
	// Ordered DESC by created_at: p2 first, then p1
	if listed[0].ID != p2.ID || len(listed[0].Tags) != 1 || listed[0].Tags[0].Name != "hike" {
		t.Errorf("unexpected listed[0]: %+v", listed[0])
	}
	if listed[1].ID != p1.ID || len(listed[1].Tags) != 2 {
		t.Errorf("unexpected listed[1]: %+v", listed[1])
	}

	// SearchPhotos loads tags
	searched, err := ps.SearchPhotos("Boxhill")
	if err != nil {
		t.Fatalf("SearchPhotos: %v", err)
	}
	if len(searched) != 1 || searched[0].ID != p1.ID || len(searched[0].Tags) != 2 {
		t.Errorf("unexpected SearchPhotos result: %+v", searched)
	}

	// GetPhotoByTag works with explicit table prefixes and loads all tags on matched photos
	byTag, err := ps.GetPhotoByTag("fujifilm")
	if err != nil {
		t.Fatalf("GetPhotoByTag: %v", err)
	}
	if len(byTag) != 1 || byTag[0].ID != p1.ID || len(byTag[0].Tags) != 2 {
		t.Errorf("unexpected GetPhotoByTag result: %+v", byTag)
	}

	// DeletePhoto removes photo and photo_tags atomically
	if err := ps.DeletePhoto(p1.ID); err != nil {
		t.Fatalf("DeletePhoto: %v", err)
	}
	deleted, err := ps.GetPhotoByID(p1.ID)
	if err != nil || deleted != nil {
		t.Fatalf("expected p1 to be deleted, got %+v, err=%v", deleted, err)
	}
	tagsLeft, err := ps.GetPhotoTags(p1.ID)
	if err != nil || len(tagsLeft) != 0 {
		t.Fatalf("expected 0 tags for deleted photo, got %+v, err=%v", tagsLeft, err)
	}
}

func TestReplacePhotoTagsAtomicAndDimensions(t *testing.T) {
	_, ps := openTestStore(t)

	p := &model.Photo{
		Filename: "dim.jpg",
		Path:     "photos/dim.jpg",
		Width:    6000,
		Height:   4000,
	}
	if err := ps.SavePhoto(p); err != nil {
		t.Fatal(err)
	}

	got, err := ps.GetPhotoByID(p.ID)
	if err != nil || got == nil {
		t.Fatalf("GetPhotoByID: %v", err)
	}
	if got.Width != 6000 || got.Height != 4000 {
		t.Errorf("expected 6000x4000, got %dx%d", got.Width, got.Height)
	}

	tags, err := ps.ReplacePhotoTags(p.ID, []string{"street", "tokyo", "street", "  "})
	if err != nil {
		t.Fatalf("ReplacePhotoTags initial: %v", err)
	}
	if len(tags) != 2 || tags[0].Name != "street" || tags[1].Name != "tokyo" {
		t.Fatalf("unexpected tags after initial replace: %+v", tags)
	}

	// Replace removes old tags and adds new ones atomically
	tags, err = ps.ReplacePhotoTags(p.ID, []string{"night"})
	if err != nil {
		t.Fatalf("ReplacePhotoTags overwrite: %v", err)
	}
	if len(tags) != 1 || tags[0].Name != "night" {
		t.Fatalf("expected only [night], got %+v", tags)
	}

	// Empty slice clears tags cleanly
	tags, err = ps.ReplacePhotoTags(p.ID, []string{})
	if err != nil {
		t.Fatalf("ReplacePhotoTags clear: %v", err)
	}
	if len(tags) != 0 {
		t.Fatalf("expected 0 tags after clear, got %+v", tags)
	}
}
