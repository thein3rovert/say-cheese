package service

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bep/imagemeta"
)

// ExtractedMetadata holds EXIF, IPTC, XMP, and dimension data read from an image file.
type ExtractedMetadata struct {
	Width        int
	Height       int
	Camera       string
	Lens         string
	Aperture     string
	ShutterSpeed string
	ISO          string
	DateTaken    string
	Caption      string
	Description  string
	Location     string
	Tags         []string
}

func detectImageFormat(r io.ReadSeeker, path string) imagemeta.ImageFormat {
	buf := make([]byte, 512)
	n, _ := r.Read(buf)
	_, _ = r.Seek(0, io.SeekStart)

	switch http.DetectContentType(buf[:n]) {
	case "image/jpeg":
		return imagemeta.JPEG
	case "image/png":
		return imagemeta.PNG
	case "image/webp":
		return imagemeta.WebP
	case "image/gif":
		return imagemeta.GIF
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return imagemeta.JPEG
	case ".png":
		return imagemeta.PNG
	case ".webp":
		return imagemeta.WebP
	case ".gif":
		return imagemeta.GIF
	case ".tif", ".tiff":
		return imagemeta.TIFF
	default:
		return imagemeta.JPEG
	}
}

// ExtractMetadata extracts EXIF, IPTC, XMP, and orientation-adjusted width/height from an image file.
// Missing or unreadable metadata is non-fatal and yields zero values for unavailable fields.
func ExtractMetadata(photoPath string) (ExtractedMetadata, error) {
	f, err := os.Open(photoPath)
	if err != nil {
		return ExtractedMetadata{}, err
	}
	defer f.Close()

	format := detectImageFormat(f, photoPath)

	var (
		meta        ExtractedMetadata
		makeStr     string
		modelStr    string
		orientation int
		city        string
		state       string
		country     string
		sublocation string
		tagSet      = make(map[string]struct{})
	)

	addTag := func(raw string) {
		for _, part := range strings.Split(raw, ",") {
			t := strings.TrimSpace(part)
			if t == "" {
				continue
			}
			if _, exists := tagSet[t]; !exists {
				tagSet[t] = struct{}{}
				meta.Tags = append(meta.Tags, t)
			}
		}
	}

	addTagsFromAny := func(v any) {
		switch val := v.(type) {
		case string:
			addTag(val)
		case []string:
			for _, item := range val {
				addTag(item)
			}
		}
	}

	res, decodeErr := imagemeta.Decode(imagemeta.Options{
		R:           f,
		ImageFormat: format,
		Sources:     imagemeta.EXIF | imagemeta.IPTC | imagemeta.XMP | imagemeta.CONFIG,
		ShouldHandleTag: func(tag imagemeta.TagInfo) bool {
			// Skip embedded thumbnail IFD1 tags so they never clobber primary image EXIF
			return !strings.HasPrefix(tag.Namespace, "IFD1")
		},
		HandleTag: func(info imagemeta.TagInfo) error {
			switch info.Source {
			case imagemeta.EXIF:
				switch info.Tag {
				case "Make":
					if s := asCleanString(info.Value); s != "" && makeStr == "" {
						makeStr = s
					}
				case "Model":
					if s := asCleanString(info.Value); s != "" && modelStr == "" {
						modelStr = s
					}
				case "LensModel":
					if s := asCleanString(info.Value); s != "" && meta.Lens == "" {
						meta.Lens = s
					}
				case "FNumber":
					if fnum, ok := asFloat(info.Value); ok && fnum > 0 && meta.Aperture == "" {
						meta.Aperture = formatAperture(fnum)
					}
				case "ExposureTime":
					if meta.ShutterSpeed == "" {
						if s := formatShutterSpeed(info.Value); s != "" {
							meta.ShutterSpeed = s
						}
					}
				case "ISO", "ISOSpeedRatings", "PhotographicSensitivity":
					if meta.ISO == "" {
						if n, ok := asInt(info.Value); ok && n > 0 {
							meta.ISO = strconv.Itoa(n)
						}
					}
				case "DateTimeOriginal", "CreateDate", "DateTimeDigitized":
					if meta.DateTaken == "" {
						if d := normalizeExifDate(asCleanString(info.Value)); d != "" {
							meta.DateTaken = d
						}
					}
				case "ImageDescription":
					if s := asCleanString(info.Value); s != "" && meta.Description == "" {
						meta.Description = s
					}
				case "Orientation":
					if n, ok := asInt(info.Value); ok && orientation == 0 {
						orientation = n
					}
				}
			case imagemeta.IPTC:
				switch info.Tag {
				case "ObjectName", "Headline":
					if s := asCleanString(info.Value); s != "" && meta.Caption == "" {
						meta.Caption = s
					}
				case "Caption-Abstract":
					if s := asCleanString(info.Value); s != "" {
						meta.Description = s
					}
				case "Keywords":
					addTagsFromAny(info.Value)
				case "Sub-location":
					if s := asCleanString(info.Value); s != "" && sublocation == "" {
						sublocation = s
					}
				case "City":
					if s := asCleanString(info.Value); s != "" && city == "" {
						city = s
					}
				case "Province-State":
					if s := asCleanString(info.Value); s != "" && state == "" {
						state = s
					}
				case "Country-PrimaryLocationName":
					if s := asCleanString(info.Value); s != "" && country == "" {
						country = s
					}
				}
			case imagemeta.XMP:
				switch info.Tag {
				case "Title", "title", "Headline":
					if s := asFirstString(info.Value); s != "" && meta.Caption == "" {
						meta.Caption = s
					}
				case "Description", "description":
					if s := asFirstString(info.Value); s != "" && meta.Description == "" {
						meta.Description = s
					}
				case "Subject", "subject":
					addTagsFromAny(info.Value)
				case "Lens", "LensModel":
					if s := asCleanString(info.Value); s != "" && meta.Lens == "" {
						meta.Lens = s
					}
				case "Location":
					if s := asCleanString(info.Value); s != "" && sublocation == "" {
						sublocation = s
					}
				case "City":
					if s := asCleanString(info.Value); s != "" && city == "" {
						city = s
					}
				case "State":
					if s := asCleanString(info.Value); s != "" && state == "" {
						state = s
					}
				case "Country":
					if s := asCleanString(info.Value); s != "" && country == "" {
						country = s
					}
				case "DateCreated", "CreateDate":
					if meta.DateTaken == "" {
						if d := normalizeExifDate(asCleanString(info.Value)); d != "" {
							meta.DateTaken = d
						}
					}
				}
			}
			return nil
		},
	})

	if decodeErr == nil {
		meta.Width = res.ImageConfig.Width
		meta.Height = res.ImageConfig.Height
	}

	// Fallback to stdlib image.DecodeConfig if imagemeta didn't return dimensions
	if meta.Width == 0 || meta.Height == 0 {
		if _, err := f.Seek(0, io.SeekStart); err == nil {
			if cfg, _, err := image.DecodeConfig(f); err == nil {
				meta.Width = cfg.Width
				meta.Height = cfg.Height
			}
		}
	}

	// Swap width/height for 90°/270° EXIF orientations (5, 6, 7, 8)
	if orientation >= 5 && orientation <= 8 && meta.Width > 0 && meta.Height > 0 {
		meta.Width, meta.Height = meta.Height, meta.Width
	}

	meta.Camera = combineCamera(makeStr, modelStr)
	meta.Location = joinLocation(sublocation, city, state, country)
	return meta, nil
}

func combineCamera(makeStr, modelStr string) string {
	makeStr = strings.TrimSpace(makeStr)
	modelStr = strings.TrimSpace(modelStr)
	if makeStr == "" {
		return modelStr
	}
	if modelStr == "" {
		return makeStr
	}
	if strings.HasPrefix(strings.ToLower(modelStr), strings.ToLower(makeStr)) {
		return modelStr
	}
	return makeStr + " " + modelStr
}

func joinLocation(parts ...string) string {
	var clean []string
	seen := make(map[string]struct{})
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		key := strings.ToLower(p)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		clean = append(clean, p)
	}
	return strings.Join(clean, ", ")
}

func formatAperture(fnum float64) string {
	rounded := math.Round(fnum*10) / 10
	return fmt.Sprintf("f/%g", rounded)
}

func formatShutterSpeed(v any) string {
	switch val := v.(type) {
	case imagemeta.Rat[uint32]:
		return formatShutterRatio(float64(val.Num()), float64(val.Den()))
	case imagemeta.Rat[int32]:
		return formatShutterRatio(float64(val.Num()), float64(val.Den()))
	default:
		if f, ok := asFloat(v); ok && f > 0 {
			return formatShutterRatio(f, 1)
		}
	}
	return ""
}

func formatShutterRatio(num, den float64) string {
	if num <= 0 || den <= 0 {
		return ""
	}
	sec := num / den
	if sec >= 1 {
		rounded := math.Round(sec*10) / 10
		return fmt.Sprintf("%gs", rounded)
	}
	recip := math.Round(1.0 / sec)
	if recip <= 1 {
		return "1s"
	}
	return fmt.Sprintf("1/%ds", int(recip))
}

func normalizeExifDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 10 {
		return ""
	}
	prefix := raw[:10]
	// Convert EXIF "YYYY:MM:DD" to ISO "YYYY-MM-DD"
	if prefix[4] == ':' && prefix[7] == ':' {
		prefix = prefix[:4] + "-" + prefix[5:7] + "-" + prefix[8:10]
	}
	if prefix[4] == '-' && prefix[7] == '-' && prefix != "0000-00-00" {
		return prefix
	}
	return ""
}

func asCleanString(v any) string {
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(strings.TrimRight(val, "\x00"))
	case []byte:
		return strings.TrimSpace(strings.TrimRight(string(val), "\x00"))
	case fmt.Stringer:
		return strings.TrimSpace(val.String())
	default:
		return ""
	}
}

func asFirstString(v any) string {
	if s := asCleanString(v); s != "" {
		return s
	}
	if list, ok := v.([]string); ok && len(list) > 0 {
		return strings.TrimSpace(list[0])
	}
	return ""
}

func asFloat(v any) (float64, bool) {
	switch val := v.(type) {
	case imagemeta.Rat[uint32]:
		return val.Float64(), true
	case imagemeta.Rat[int32]:
		return val.Float64(), true
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func asInt(v any) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case int16:
		return int(val), true
	case int32:
		return int(val), true
	case int64:
		return int(val), true
	case uint16:
		return int(val), true
	case uint32:
		return int(val), true
	case uint64:
		return int(val), true
	case []uint16:
		if len(val) > 0 {
			return int(val[0]), true
		}
	case []uint32:
		if len(val) > 0 {
			return int(val[0]), true
		}
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(val))
		return n, err == nil
	}
	return 0, false
}
