package service

import (
	"image"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

const (
	maxThumbnailWidth = 800
	maxPreviewEdge    = 2048
)

func variantFilename(photoPath string) string {
	base := filepath.Base(photoPath)
	ext := filepath.Ext(base)
	if strings.EqualFold(ext, ".jpg") {
		return base
	}
	return strings.TrimSuffix(base, ext) + ".jpg"
}

// GenerateThumbnail creates a JPEG grid thumbnail with max width 800px (preserving aspect ratio,
// respecting EXIF orientation, and without upscaling smaller images).
func GenerateThumbnail(photoPath string, photosDir string) (string, error) {
	thumbsDir := filepath.Join(photosDir, "thumbs")
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		return "", err
	}

	filename := variantFilename(photoPath)
	thumbPath := filepath.Join(thumbsDir, filename)
	relThumbPath := filepath.Join("photos", "thumbs", filename)

	if _, err := os.Stat(thumbPath); err == nil {
		return relThumbPath, nil
	}

	src, err := imaging.Open(photoPath, imaging.AutoOrientation(true))
	if err != nil {
		return "", err
	}
	if err := saveThumbnailFromImage(src, thumbPath); err != nil {
		return "", err
	}
	return relThumbPath, nil
}

// GeneratePreview creates a fast Lightbox JPEG preview (max 2048px longest edge, JPEG quality 85)
// so large camera originals load rapidly over remote links while staying sharp on high-DPI displays.
func GeneratePreview(photoPath string, photosDir string) (string, error) {
	previewsDir := filepath.Join(photosDir, "previews")
	if err := os.MkdirAll(previewsDir, 0755); err != nil {
		return "", err
	}

	filename := variantFilename(photoPath)
	previewPath := filepath.Join(previewsDir, filename)
	relPreviewPath := filepath.Join("photos", "previews", filename)

	if _, err := os.Stat(previewPath); err == nil {
		return relPreviewPath, nil
	}

	src, err := imaging.Open(photoPath, imaging.AutoOrientation(true))
	if err != nil {
		return "", err
	}
	if err := savePreviewFromImage(src, previewPath); err != nil {
		return "", err
	}
	return relPreviewPath, nil
}

// GenerateVariants decodes the source image at most once to generate both grid thumbnail and Lightbox preview.
func GenerateVariants(photoPath string, photosDir string) (thumbRel string, previewRel string, err error) {
	thumbsDir := filepath.Join(photosDir, "thumbs")
	previewsDir := filepath.Join(photosDir, "previews")
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(previewsDir, 0755); err != nil {
		return "", "", err
	}

	filename := variantFilename(photoPath)
	thumbPath := filepath.Join(thumbsDir, filename)
	previewPath := filepath.Join(previewsDir, filename)
	thumbRel = filepath.Join("photos", "thumbs", filename)
	previewRel = filepath.Join("photos", "previews", filename)

	_, thumbErr := os.Stat(thumbPath)
	_, previewErr := os.Stat(previewPath)
	needThumb := thumbErr != nil
	needPreview := previewErr != nil

	if !needThumb && !needPreview {
		return thumbRel, previewRel, nil
	}

	src, err := imaging.Open(photoPath, imaging.AutoOrientation(true))
	if err != nil {
		return "", "", err
	}

	if needPreview {
		if err := savePreviewFromImage(src, previewPath); err != nil {
			return "", "", err
		}
	}
	if needThumb {
		if err := saveThumbnailFromImage(src, thumbPath); err != nil {
			return "", "", err
		}
	}
	return thumbRel, previewRel, nil
}

func saveThumbnailFromImage(src image.Image, destPath string) error {
	thumb := src
	if src.Bounds().Dx() > maxThumbnailWidth {
		thumb = imaging.Resize(src, maxThumbnailWidth, 0, imaging.Lanczos)
	}
	return imaging.Save(thumb, destPath, imaging.JPEGQuality(85))
}

func savePreviewFromImage(src image.Image, destPath string) error {
	preview := src
	bounds := src.Bounds()
	if bounds.Dx() > maxPreviewEdge || bounds.Dy() > maxPreviewEdge {
		preview = imaging.Fit(src, maxPreviewEdge, maxPreviewEdge, imaging.Lanczos)
	}
	return imaging.Save(preview, destPath, imaging.JPEGQuality(85))
}
