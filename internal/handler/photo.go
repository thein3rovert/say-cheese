package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/thein3rovert/gallery/internal/model"
	"github.com/thein3rovert/gallery/internal/service"
)

const defaultMaxUploadBytes int64 = 50 << 20 // 50 MB

var allowedImageMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// PhotoHandler wires HTTP to the photo service.
type PhotoHandler struct {
	svc            *service.PhotoService
	dataDir        string
	maxUploadBytes int64
}

func NewPhotoHandler(svc *service.PhotoService, dataDir string) *PhotoHandler {
	if dataDir == "" {
		dataDir = "./data"
	}
	return &PhotoHandler{
		svc:            svc,
		dataDir:        dataDir,
		maxUploadBytes: defaultMaxUploadBytes,
	}
}

// sanitizeFilename strips any directory components (both / and \) and unsafe characters.
func sanitizeFilename(raw string) string {
	normalized := strings.ReplaceAll(raw, "\\", "/")
	base := filepath.Base(normalized)
	if base == "." || base == "/" || base == ".." {
		return "photo"
	}

	var b strings.Builder
	for _, r := range base {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '.' || r == '-' || r == '_' || r == ' ' || r == '(' || r == ')':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}

	cleaned := strings.TrimSpace(strings.TrimLeft(b.String(), "."))
	if cleaned == "" {
		return "photo"
	}
	return cleaned
}

func (h *PhotoHandler) ListPhotos(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Has("limit") || q.Has("offset") {
		limit := 24
		if raw := q.Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 {
				respondError(w, http.StatusBadRequest, "invalid limit parameter")
				return
			}
			if parsed > 100 {
				parsed = 100
			}
			limit = parsed
		}

		offset := 0
		if raw := q.Get("offset"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 0 {
				respondError(w, http.StatusBadRequest, "invalid offset parameter")
				return
			}
			offset = parsed
		}

		photos, total, err := h.svc.ListPhotosPage(limit, offset)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to list photos")
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{
			"photos":   photos,
			"total":    total,
			"limit":    limit,
			"offset":   offset,
			"has_more": offset+len(photos) < total,
		})
		return
	}

	photos, err := h.svc.ListPhotos()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list photos")
		return
	}
	respondJSON(w, http.StatusOK, photos)
}

func (h *PhotoHandler) GetPhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "photo ID is required")
		return
	}

	photo, err := h.svc.GetPhoto(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get photo")
		return
	}
	if photo == nil {
		respondError(w, http.StatusNotFound, "photo not found")
		return
	}
	respondJSON(w, http.StatusOK, photo)
}

type photoUpdateRequest struct {
	Caption      string       `json:"caption"`
	Description  string       `json:"description"`
	Camera       string       `json:"camera"`
	Lens         string       `json:"lens"`
	Aperture     string       `json:"aperture"`
	ShutterSpeed string       `json:"shutter_speed"`
	ISO          string       `json:"iso"`
	Location     string       `json:"location"`
	DateTaken    string       `json:"date_taken"`
	TagNames     *[]string    `json:"tag_names,omitempty"`
	Tags         *[]model.Tag `json:"tags,omitempty"`
}

func (h *PhotoHandler) ListTags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.svc.ListTags()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list tags")
		return
	}
	respondJSON(w, http.StatusOK, tags)
}

func (h *PhotoHandler) UpdatePhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "photo ID is required")
		return
	}

	photo, err := h.svc.GetPhoto(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get photo")
		return
	}
	if photo == nil {
		respondError(w, http.StatusNotFound, "photo not found")
		return
	}

	// Parse JSON body
	var update photoUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Only update allowed fields
	photo.Caption = update.Caption
	photo.Description = update.Description
	photo.Camera = update.Camera
	photo.Lens = update.Lens
	photo.Aperture = update.Aperture
	photo.ShutterSpeed = update.ShutterSpeed
	photo.ISO = update.ISO
	photo.Location = update.Location
	photo.DateTaken = update.DateTaken

	if err := h.svc.UpdatePhoto(photo); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to update photo")
		return
	}

	// Atomically update tags when provided in the request
	if update.TagNames != nil {
		tags, err := h.svc.ReplaceTags(photo.ID, *update.TagNames)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to update photo tags")
			return
		}
		photo.Tags = tags
	} else if update.Tags != nil {
		names := make([]string, 0, len(*update.Tags))
		for _, t := range *update.Tags {
			names = append(names, t.Name)
		}
		tags, err := h.svc.ReplaceTags(photo.ID, names)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to update photo tags")
			return
		}
		photo.Tags = tags
	}

	respondJSON(w, http.StatusOK, photo)
}

func (h *PhotoHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	maxBytes := h.maxUploadBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxUploadBytes
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			respondError(w, http.StatusRequestEntityTooLarge, "uploaded file exceeds maximum size limit")
			return
		}
		respondError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		respondError(w, http.StatusBadRequest, "photo file is required")
		return
	}
	defer file.Close()

	// Inspect magic bytes to verify the upload is a supported image
	sniff := make([]byte, 512)
	n, err := file.Read(sniff)
	if err != nil && !errors.Is(err, io.EOF) {
		respondError(w, http.StatusBadRequest, "could not read uploaded file")
		return
	}
	sniff = sniff[:n]
	detectedMIME := http.DetectContentType(sniff)
	fallbackExt, ok := allowedImageMIME[detectedMIME]
	if !ok {
		respondError(w, http.StatusUnsupportedMediaType, "unsupported file type: only JPEG, PNG, GIF, and WebP images are allowed")
		return
	}

	photosDir := filepath.Join(h.dataDir, "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		respondError(w, http.StatusInternalServerError, "could not create photos directory")
		return
	}

	safeName := sanitizeFilename(header.Filename)
	if filepath.Ext(safeName) == "" {
		safeName += fallbackExt
	}
	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), safeName)
	savePath := filepath.Join(photosDir, filename)

	// Belt-and-suspenders containment check
	absPhotosDir, err := filepath.Abs(photosDir)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "invalid photos directory")
		return
	}
	absSavePath, err := filepath.Abs(savePath)
	if err != nil || !strings.HasPrefix(absSavePath, absPhotosDir+string(os.PathSeparator)) {
		respondError(w, http.StatusBadRequest, "invalid filename")
		return
	}

	destination, err := os.Create(savePath)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "could not save file")
		return
	}

	if _, err := io.Copy(destination, io.MultiReader(bytes.NewReader(sniff), file)); err != nil {
		_ = destination.Close()
		_ = os.Remove(savePath)
		respondError(w, http.StatusInternalServerError, "could not write file")
		return
	}
	if err := destination.Close(); err != nil {
		_ = os.Remove(savePath)
		respondError(w, http.StatusInternalServerError, "could not finalize file")
		return
	}

	// Generate grid thumbnail (800px), Lightbox preview (2048px), and tiny LQIP blur placeholder in one decode
	thumbPath, previewPath, blurDataURL, err := service.GenerateVariants(savePath, photosDir)
	if err != nil {
		log.Printf("Failed to generate image variants: %v", err)
		thumbPath = ""
		previewPath = ""
		blurDataURL = ""
	}

	// Auto-extract EXIF, IPTC, XMP, and image dimensions; allow explicit form overrides
	meta, err := service.ExtractMetadata(savePath)
	if err != nil {
		log.Printf("Warning: metadata extraction failed for %s: %v", safeName, err)
	}

	override := func(formKey, fallback string) string {
		if v := strings.TrimSpace(r.FormValue(formKey)); v != "" {
			return v
		}
		return fallback
	}

	photo := &model.Photo{
		Filename:      safeName,
		Path:          filepath.Join("photos", filename),
		ThumbnailPath: thumbPath,
		PreviewPath:   previewPath,
		BlurDataURL:   blurDataURL,
		Width:         meta.Width,
		Height:        meta.Height,
		Caption:       override("caption", meta.Caption),
		Description:   override("description", meta.Description),
		Camera:        override("camera", meta.Camera),
		Lens:          override("lens", meta.Lens),
		Aperture:      override("aperture", meta.Aperture),
		ShutterSpeed:  override("shutter_speed", meta.ShutterSpeed),
		ISO:           override("iso", meta.ISO),
		Location:      override("location", meta.Location),
		DateTaken:     override("date_taken", meta.DateTaken),
		Tags:          []model.Tag{},
	}

	if err := h.svc.SavePhoto(photo); err != nil {
		_ = os.Remove(savePath)
		if thumbPath != "" {
			_ = os.Remove(filepath.Join(h.dataDir, thumbPath))
		}
		if previewPath != "" {
			_ = os.Remove(filepath.Join(h.dataDir, previewPath))
		}
		respondError(w, http.StatusInternalServerError, "could not save photo metadata")
		return
	}

	allTags := append([]string{}, meta.Tags...)
	if tagsValue := r.FormValue("tags"); tagsValue != "" {
		allTags = append(allTags, parseTagList(tagsValue)...)
	}
	if len(allTags) > 0 {
		tags, err := h.svc.ReplaceTags(photo.ID, allTags)
		if err != nil {
			log.Printf("Warning: failed to attach tags to %s: %v", photo.ID, err)
		} else {
			photo.Tags = tags
		}
	}

	respondJSON(w, http.StatusCreated, photo)
}

func parseTagList(raw string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\t' || r == ' '
	}) {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (h *PhotoHandler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondError(w, http.StatusBadRequest, "photo ID is required")
		return
	}

	photo, err := h.svc.GetPhoto(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get photo")
		return
	}
	if photo == nil {
		respondError(w, http.StatusNotFound, "photo not found")
		return
	}

	// Delete original file, thumbnail, and preview from disk
	filePath := filepath.Join(h.dataDir, photo.Path)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: could not delete file %s: %v", filePath, err)
	}
	if photo.ThumbnailPath != "" {
		thumbFilePath := filepath.Join(h.dataDir, photo.ThumbnailPath)
		if err := os.Remove(thumbFilePath); err != nil && !os.IsNotExist(err) {
			log.Printf("Warning: could not delete thumbnail %s: %v", thumbFilePath, err)
		}
	}
	if photo.PreviewPath != "" {
		previewFilePath := filepath.Join(h.dataDir, photo.PreviewPath)
		if err := os.Remove(previewFilePath); err != nil && !os.IsNotExist(err) {
			log.Printf("Warning: could not delete preview %s: %v", previewFilePath, err)
		}
	}

	// Delete from DB
	if err := h.svc.DeletePhoto(id); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to delete photo")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *PhotoHandler) SearchPhotos(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	var photos []model.Photo
	var err error

	if strings.HasPrefix(query, "tags:") {
		tagName := strings.TrimPrefix(query, "tags:")
		photos, err = h.svc.GetByTag(tagName)
	} else {
		photos, err = h.svc.Search(query)
	}

	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to search photos")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"photos":       photos,
		"search_query": query,
	})
}
