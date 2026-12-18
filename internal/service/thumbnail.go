package service

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

const maxThumbnailWidth = 800

// GenerateThumbnail creates a JPEG thumbnail with max width 800px (preserving aspect ratio,
// respecting EXIF orientation, and without upscaling smaller images).
func GenerateThumbnail(photoPath string, photosDir string) (string, error) {
	thumbsDir := filepath.Join(photosDir, "thumbs")
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		return "", err
	}

	// Keep existing .jpg filename unchanged; normalize other extensions (e.g. .png, .jpeg) to .jpg
	base := filepath.Base(photoPath)
	ext := filepath.Ext(base)
	thumbFilename := base
	if !strings.EqualFold(ext, ".jpg") {
		thumbFilename = strings.TrimSuffix(base, ext) + ".jpg"
	}

	thumbPath := filepath.Join(thumbsDir, thumbFilename)
	relThumbPath := filepath.Join("photos", "thumbs", thumbFilename)

	// Skip decoding if thumbnail already exists on disk
	if _, err := os.Stat(thumbPath); err == nil {
		return relThumbPath, nil
	}

	src, err := imaging.Open(photoPath, imaging.AutoOrientation(true))
	if err != nil {
		return "", err
	}

	thumb := src
	if src.Bounds().Dx() > maxThumbnailWidth {
		thumb = imaging.Resize(src, maxThumbnailWidth, 0, imaging.Lanczos)
	}

	if err := imaging.Save(thumb, thumbPath, imaging.JPEGQuality(85)); err != nil {
		return "", err
	}

	return relThumbPath, nil
}
