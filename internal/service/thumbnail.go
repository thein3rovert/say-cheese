package service

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

const (
	maxThumbnailWidth = 800
	maxPreviewEdge    = 2048
	blurPlaceholderW  = 24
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

// GenerateBlurDataURL encodes a tiny ~24px JPEG LQIP data URI for instant blur-up grid rendering.
func GenerateBlurDataURL(src image.Image) (string, error) {
	tiny := src
	if src.Bounds().Dx() > blurPlaceholderW {
		tiny = imaging.Resize(src, blurPlaceholderW, 0, imaging.Linear)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, tiny, &jpeg.Options{Quality: 45}); err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// GenerateBlurDataURLFromFile decodes an image (preferring a small thumbnail when available)
// and returns a tiny base64 JPEG data URI.
func GenerateBlurDataURLFromFile(imgPath string) (string, error) {
	src, err := imaging.Open(imgPath, imaging.AutoOrientation(true))
	if err != nil {
		return "", err
	}
	return GenerateBlurDataURL(src)
}

// GenerateVariants decodes the source image at most once to generate grid thumbnail,
// Lightbox preview, and tiny inline LQIP blur placeholder.
func GenerateVariants(photoPath string, photosDir string) (thumbRel string, previewRel string, blurDataURL string, err error) {
	thumbsDir := filepath.Join(photosDir, "thumbs")
	previewsDir := filepath.Join(photosDir, "previews")
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		return "", "", "", err
	}
	if err := os.MkdirAll(previewsDir, 0755); err != nil {
		return "", "", "", err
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
		// Decode the tiny 800px thumbnail instead of the full original to compute the 24px LQIP rapidly.
		blur, blurErr := GenerateBlurDataURLFromFile(thumbPath)
		if blurErr != nil {
			blur = ""
		}
		return thumbRel, previewRel, blur, nil
	}

	src, err := imaging.Open(photoPath, imaging.AutoOrientation(true))
	if err != nil {
		return "", "", "", err
	}

	if needPreview {
		if err := savePreviewFromImage(src, previewPath); err != nil {
			return "", "", "", err
		}
	}
	if needThumb {
		if err := saveThumbnailFromImage(src, thumbPath); err != nil {
			return "", "", "", err
		}
	}
	blur, blurErr := GenerateBlurDataURL(src)
	if blurErr == nil {
		blurDataURL = blur
	}
	return thumbRel, previewRel, blurDataURL, nil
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
