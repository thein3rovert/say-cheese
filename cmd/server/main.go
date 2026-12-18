package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/thein3rovert/gallery/internal/auth"
	"github.com/thein3rovert/gallery/internal/handler"
	"github.com/thein3rovert/gallery/internal/middleware"
	"github.com/thein3rovert/gallery/internal/model"
	"github.com/thein3rovert/gallery/internal/service"
	"github.com/thein3rovert/gallery/internal/store"
)

func main() {
	// ── Data directory (Docker volume mount point) ──
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	photosDir := filepath.Join(dataDir, "photos")
	thumbsDir := filepath.Join(photosDir, "thumbs")
	previewsDir := filepath.Join(photosDir, "previews")

	// Ensure directories exist
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		log.Fatalf("Failed to create photos directory: %v", err)
	}
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		log.Fatalf("Failed to create thumbs directory: %v", err)
	}
	if err := os.MkdirAll(previewsDir, 0755); err != nil {
		log.Fatalf("Failed to create previews directory: %v", err)
	}

	// ── Data layer ──
	dbPath := filepath.Join(dataDir, "gallery.db")
	db, err := store.NewSQLiteStore(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialise store: %v", err)
	}
	defer db.Close()

	photoStore := store.NewPhotoStore(db.DB())

	// Auto-scan photos directory on startup
	scanPhotos(photoStore, dataDir, photosDir)

	// ── Auth layer ──
	authMgr, err := auth.NewManager(auth.Config{
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		APIToken:      os.Getenv("ADMIN_API_TOKEN"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
	})
	if err != nil {
		log.Fatalf("Failed to initialise auth manager: %v", err)
	}
	if !authMgr.IsPasswordConfigured() {
		log.Println("Warning: ADMIN_PASSWORD is not set — /admin login is disabled until configured")
	}
	if !authMgr.IsTokenConfigured() {
		log.Println("Info: ADMIN_API_TOKEN is not set — Bearer token CLI auth is disabled")
	}

	// ── Service & Handler layer ──
	photoService := service.NewPhotoService(photoStore)
	photoHandler := handler.NewPhotoHandler(photoService, dataDir)

	port := os.Getenv("PORT")
	if port == "" {
		port = "7070"
	}

	frontendDir := os.Getenv("FRONTEND_DIR")
	if frontendDir == "" {
		frontendDir = "./web/dist"
	}

	mux := buildMux(photoHandler, authMgr, photosDir, frontendDir)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           middleware.CORS(middleware.CustomLogger(mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Gallery server starting on http://localhost:%s", port)
		log.Printf("Data directory: %s", dataDir)
		log.Printf("Frontend directory: %s", frontendDir)
		log.Printf("API: http://localhost:%s/api/photos", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown error: %v", err)
	}
	if err := db.Close(); err != nil {
		log.Printf("Database close error: %v", err)
	}
	log.Println("Server stopped cleanly")
}

func buildMux(photoHandler *handler.PhotoHandler, authMgr *auth.Manager, photosDir string, frontendDir string) *http.ServeMux {
	mux := http.NewServeMux()

	// Auth routes
	mux.HandleFunc("POST /api/auth/login", authMgr.HandleLogin)
	mux.HandleFunc("POST /api/auth/logout", authMgr.HandleLogout)
	mux.HandleFunc("GET /api/auth/me", authMgr.HandleMe)

	// Public read API routes
	mux.HandleFunc("GET /api/photos", photoHandler.ListPhotos)
	mux.HandleFunc("GET /api/photos/search", photoHandler.SearchPhotos)
	mux.HandleFunc("GET /api/photos/{id}", photoHandler.GetPhoto)
	mux.HandleFunc("GET /api/tags", photoHandler.ListTags)

	// Protected mutating API routes
	mux.HandleFunc("POST /api/photos/upload", authMgr.RequireAdmin(photoHandler.UploadPhoto))
	mux.HandleFunc("PUT /api/photos/{id}", authMgr.RequireAdmin(photoHandler.UpdatePhoto))
	mux.HandleFunc("DELETE /api/photos/{id}", authMgr.RequireAdmin(photoHandler.DeletePhoto))

	// RSS feed
	mux.HandleFunc("GET /rss.xml", photoHandler.RSSFeed)

	// Static file server for photos (timestamp-prefixed immutable files)
	photoServer := http.StripPrefix("/photos/", http.FileServer(http.Dir(photosDir)))
	mux.HandleFunc("/photos/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		photoServer.ServeHTTP(w, r)
	})

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Serve frontend static files and SPA routing safely
	absFrontendDir, _ := filepath.Abs(frontendDir)
	fs := http.FileServer(http.Dir(frontendDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/photos/") {
			http.NotFound(w, r)
			return
		}

		cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if cleanPath != "." && cleanPath != "" {
			fullPath := filepath.Join(absFrontendDir, cleanPath)
			if strings.HasPrefix(fullPath, absFrontendDir+string(os.PathSeparator)) {
				if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
					fs.ServeHTTP(w, r)
					return
				}
			}
		}

		http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
	})

	return mux
}

// scanPhotos walks the photos directory, registers new files, and removes orphaned DB entries
var exportCountSuffix = regexp.MustCompile(`(?i)\s*\(\s*\d+\s+of\s+\d+\s*\)\s*$`)

func cleanCaptionText(s string) string {
	return strings.TrimSpace(exportCountSuffix.ReplaceAllString(s, ""))
}

func scanPhotos(ps *store.PhotoStore, dataDir string, photosDir string) {
	if _, err := os.Stat(photosDir); os.IsNotExist(err) {
		log.Println("photos directory does not exist, skipping scan")
		return
	}

	existing, err := ps.ListPhotos()
	if err != nil {
		log.Printf("Warning: could not list existing photos: %v", err)
		return
	}

	// Build set of files on disk
	entries, err := os.ReadDir(photosDir)
	if err != nil {
		log.Printf("Warning: could not read photos dir: %v", err)
		return
	}

	onDisk := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == ".gitkeep" {
			continue
		}
		onDisk[filepath.Join("photos", entry.Name())] = true
	}

	// Remove orphaned DB entries (photos deleted from disk)
	for _, p := range existing {
		if !onDisk[p.Path] {
			if p.ThumbnailPath != "" {
				_ = os.Remove(filepath.Join(dataDir, p.ThumbnailPath))
			}
			if p.PreviewPath != "" {
				_ = os.Remove(filepath.Join(dataDir, p.PreviewPath))
			}
			if err := ps.DeletePhoto(p.ID); err != nil {
				log.Printf("Failed to remove orphaned photo %s: %v", p.Path, err)
			} else {
				log.Printf("Removed orphaned photo: %s", p.Path)
			}
		}
	}

	// Register new files and backfill missing dimensions/EXIF/variants on existing rows
	registered := make(map[string]bool)
	for _, p := range existing {
		registered[p.Path] = true
		if !onDisk[p.Path] {
			continue
		}
		fullPath := filepath.Join(dataDir, p.Path)
		updated := false

		if p.ThumbnailPath == "" || p.PreviewPath == "" || p.BlurDataURL == "" {
			thumbPath, previewPath, blurDataURL, err := service.GenerateVariants(fullPath, photosDir)
			if err != nil {
				log.Printf("Warning: could not backfill variants for %s: %v", p.Filename, err)
			} else {
				if p.ThumbnailPath == "" && thumbPath != "" {
					p.ThumbnailPath = thumbPath
					updated = true
				}
				if p.PreviewPath == "" && previewPath != "" {
					p.PreviewPath = previewPath
					updated = true
				}
				if p.BlurDataURL == "" && blurDataURL != "" {
					p.BlurDataURL = blurDataURL
					updated = true
				}
			}
		}

		if p.Width == 0 || p.Height == 0 {
			if meta, err := service.ExtractMetadata(fullPath); err == nil {
				if p.Width == 0 && meta.Width > 0 {
					p.Width = meta.Width
					updated = true
				}
				if p.Height == 0 && meta.Height > 0 {
					p.Height = meta.Height
					updated = true
				}
				if p.Camera == "" && meta.Camera != "" {
					p.Camera = meta.Camera
					updated = true
				}
				if p.Lens == "" && meta.Lens != "" {
					p.Lens = meta.Lens
					updated = true
				}
				if p.Aperture == "" && meta.Aperture != "" {
					p.Aperture = meta.Aperture
					updated = true
				}
				if p.ShutterSpeed == "" && meta.ShutterSpeed != "" {
					p.ShutterSpeed = meta.ShutterSpeed
					updated = true
				}
				if p.ISO == "" && meta.ISO != "" {
					p.ISO = meta.ISO
					updated = true
				}
				if p.DateTaken == "" && meta.DateTaken != "" {
					p.DateTaken = meta.DateTaken
					updated = true
				}
				if p.Location == "" && meta.Location != "" {
					p.Location = meta.Location
					updated = true
				}
				if p.Description == "" && meta.Description != "" {
					p.Description = meta.Description
					updated = true
				}
			}
		}

		if cleaned := cleanCaptionText(p.Caption); cleaned != p.Caption {
			p.Caption = cleaned
			updated = true
		}

		if updated {
			if err := ps.UpdatePhoto(&p); err != nil {
				log.Printf("Warning: failed to backfill metadata/variants for %s: %v", p.Filename, err)
			} else {
				log.Printf("Backfilled photo: %s (%dx%d)", p.Filename, p.Width, p.Height)
			}
		}
	}

	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == ".gitkeep" {
			continue
		}

		relPath := filepath.Join("photos", entry.Name())
		if registered[relPath] {
			continue
		}

		fullPath := filepath.Join(photosDir, entry.Name())
		thumbPath, previewPath, blurDataURL, err := service.GenerateVariants(fullPath, photosDir)
		if err != nil {
			log.Printf("Warning: could not generate variants for %s: %v", entry.Name(), err)
			thumbPath = ""
			previewPath = ""
			blurDataURL = ""
		}

		meta, err := service.ExtractMetadata(fullPath)
		if err != nil {
			log.Printf("Warning: could not extract metadata for %s: %v", entry.Name(), err)
		}

		caption := cleanCaptionText(meta.Caption)
		if caption == "" {
			name := entry.Name()
			if idx := strings.Index(name, "_"); idx > 0 {
				name = name[idx+1:]
			}
			caption = strings.TrimSuffix(name, filepath.Ext(name))
			caption = strings.ReplaceAll(caption, "-", " ")
			caption = strings.ReplaceAll(caption, "_", " ")
			caption = cleanCaptionText(caption)
		}

		photo := &model.Photo{
			Filename:      entry.Name(),
			Path:          relPath,
			ThumbnailPath: thumbPath,
			PreviewPath:   previewPath,
			BlurDataURL:   blurDataURL,
			Width:         meta.Width,
			Height:        meta.Height,
			Caption:       caption,
			Description:   meta.Description,
			Camera:        meta.Camera,
			Lens:          meta.Lens,
			Aperture:      meta.Aperture,
			ShutterSpeed:  meta.ShutterSpeed,
			ISO:           meta.ISO,
			Location:      meta.Location,
			DateTaken:     meta.DateTaken,
		}
		if err := ps.SavePhoto(photo); err != nil {
			log.Printf("Failed to register %s: %v", entry.Name(), err)
		} else {
			if len(meta.Tags) > 0 {
				if _, err := ps.ReplacePhotoTags(photo.ID, meta.Tags); err != nil {
					log.Printf("Warning: could not attach extracted tags for %s: %v", entry.Name(), err)
				}
			}
			log.Printf("Registered photo: %s (%dx%d)", entry.Name(), photo.Width, photo.Height)
		}
	}
}
