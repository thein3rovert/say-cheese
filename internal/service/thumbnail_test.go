package service

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 120, A: 255})
		}
	}
	return img
}

func saveJPEG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create jpeg: %v", err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
}

func savePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create png: %v", err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
}

func TestGenerateThumbnailResizesLargeImage(t *testing.T) {
	photosDir := filepath.Join(t.TempDir(), "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcPath := filepath.Join(photosDir, "large.jpg")
	saveJPEG(t, srcPath, createTestImage(1600, 1200))

	relThumb, err := GenerateThumbnail(srcPath, photosDir)
	if err != nil {
		t.Fatalf("GenerateThumbnail: %v", err)
	}
	if relThumb != filepath.Join("photos", "thumbs", "large.jpg") {
		t.Fatalf("unexpected relThumb: %q", relThumb)
	}

	f, err := os.Open(filepath.Join(photosDir, "thumbs", "large.jpg"))
	if err != nil {
		t.Fatalf("open thumb: %v", err)
	}
	defer f.Close()
	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatalf("decode thumb config: %v", err)
	}
	if format != "jpeg" {
		t.Errorf("expected jpeg format, got %q", format)
	}
	if cfg.Width != 800 || cfg.Height != 600 {
		t.Errorf("expected 800x600 thumbnail, got %dx%d", cfg.Width, cfg.Height)
	}
}

func TestGenerateThumbnailDoesNotUpscaleSmallImage(t *testing.T) {
	photosDir := filepath.Join(t.TempDir(), "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcPath := filepath.Join(photosDir, "small.jpg")
	saveJPEG(t, srcPath, createTestImage(400, 300))

	if _, err := GenerateThumbnail(srcPath, photosDir); err != nil {
		t.Fatalf("GenerateThumbnail: %v", err)
	}

	f, err := os.Open(filepath.Join(photosDir, "thumbs", "small.jpg"))
	if err != nil {
		t.Fatalf("open thumb: %v", err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatalf("decode thumb config: %v", err)
	}
	if cfg.Width != 400 || cfg.Height != 300 {
		t.Errorf("expected small image to stay 400x300, got %dx%d", cfg.Width, cfg.Height)
	}
}

func TestGenerateThumbnailConvertsPNGToJPEG(t *testing.T) {
	photosDir := filepath.Join(t.TempDir(), "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcPath := filepath.Join(photosDir, "shot.png")
	savePNG(t, srcPath, createTestImage(1000, 500))

	relThumb, err := GenerateThumbnail(srcPath, photosDir)
	if err != nil {
		t.Fatalf("GenerateThumbnail: %v", err)
	}
	if !strings.HasSuffix(relThumb, "shot.jpg") {
		t.Fatalf("expected .jpg thumbnail for png input, got %q", relThumb)
	}

	f, err := os.Open(filepath.Join(photosDir, "thumbs", "shot.jpg"))
	if err != nil {
		t.Fatalf("open thumb: %v", err)
	}
	defer f.Close()
	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatalf("decode thumb config: %v", err)
	}
	if format != "jpeg" {
		t.Errorf("expected jpeg output, got %q", format)
	}
	if cfg.Width != 800 || cfg.Height != 400 {
		t.Errorf("expected 800x400, got %dx%d", cfg.Width, cfg.Height)
	}
}

func TestGenerateThumbnailSkipsExistingWithoutDecoding(t *testing.T) {
	photosDir := filepath.Join(t.TempDir(), "photos")
	thumbsDir := filepath.Join(photosDir, "thumbs")
	if err := os.MkdirAll(thumbsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Put invalid bytes at source path, but pre-create thumbnail — if stat happens before decode, this succeeds.
	srcPath := filepath.Join(photosDir, "already.jpg")
	if err := os.WriteFile(srcPath, []byte("not-an-image"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(thumbsDir, "already.jpg"), []byte("existing-thumb"), 0644); err != nil {
		t.Fatal(err)
	}

	relThumb, err := GenerateThumbnail(srcPath, photosDir)
	if err != nil {
		t.Fatalf("expected existing thumbnail to short-circuit without decoding, got err: %v", err)
	}
	if relThumb != filepath.Join("photos", "thumbs", "already.jpg") {
		t.Errorf("unexpected relThumb: %q", relThumb)
	}
}

func TestGenerateVariantsCreatesThumbnailAndPreview(t *testing.T) {
	photosDir := filepath.Join(t.TempDir(), "photos")
	if err := os.MkdirAll(photosDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcPath := filepath.Join(photosDir, "hires.jpg")
	saveJPEG(t, srcPath, createTestImage(3000, 2000))

	relThumb, relPreview, blurDataURL, err := GenerateVariants(srcPath, photosDir)
	if err != nil {
		t.Fatalf("GenerateVariants: %v", err)
	}
	if relThumb != filepath.Join("photos", "thumbs", "hires.jpg") {
		t.Errorf("unexpected relThumb: %q", relThumb)
	}
	if relPreview != filepath.Join("photos", "previews", "hires.jpg") {
		t.Errorf("unexpected relPreview: %q", relPreview)
	}
	if len(blurDataURL) < 30 || blurDataURL[:23] != "data:image/jpeg;base64," {
		t.Errorf("expected JPEG data URI blur placeholder, got %q", blurDataURL)
	}

	f, err := os.Open(filepath.Join(photosDir, "previews", "hires.jpg"))
	if err != nil {
		t.Fatalf("open preview: %v", err)
	}
	defer f.Close()
	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatalf("decode preview config: %v", err)
	}
	if format != "jpeg" {
		t.Errorf("expected jpeg preview, got %q", format)
	}
	if cfg.Width != 2048 || cfg.Height != 1365 {
		t.Errorf("expected 2048x1365 preview, got %dx%d", cfg.Width, cfg.Height)
	}
}
