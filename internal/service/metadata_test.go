package service

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

// injectJPEGApp1 inserts an APP1 segment (e.g. XMP packet) right after JPEG SOI (0xFFD8).
func injectJPEGApp1(jpegBytes []byte, payload []byte) []byte {
	var out bytes.Buffer
	out.Write(jpegBytes[:2]) // SOI
	segLen := len(payload) + 2
	out.Write([]byte{0xFF, 0xE1, byte(segLen >> 8), byte(segLen & 0xFF)})
	out.Write(payload)
	out.Write(jpegBytes[2:])
	return out.Bytes()
}

func TestExtractMetadataDimensionsAndXMP(t *testing.T) {
	dir := t.TempDir()

	// Encode a 1200x800 JPEG and inject a real Adobe XMP APP1 packet
	var rawBuf bytes.Buffer
	if err := jpeg.Encode(&rawBuf, createTestImage(1200, 800), nil); err != nil {
		t.Fatal(err)
	}
	xmpXML := `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about=""
    xmlns:dc="http://purl.org/dc/elements/1.1/"
    xmlns:photoshop="http://ns.adobe.com/photoshop/1.0/"
    xmlns:aux="http://ns.adobe.com/exif/1.0/aux/"
    photoshop:City="Surrey"
    photoshop:Country="UK"
    photoshop:DateCreated="2026-05-23T09:15:00"
    aux:Lens="XF23mmF2 R WR">
   <dc:title><rdf:Alt><rdf:li xml:lang="x-default">Boxhill Sunrise</rdf:li></rdf:Alt></dc:title>
   <dc:description><rdf:Alt><rdf:li xml:lang="x-default">Early morning mist over the hills</rdf:li></rdf:Alt></dc:description>
   <dc:subject><rdf:Bag><rdf:li>fujifilm</rdf:li><rdf:li>hike</rdf:li></rdf:Bag></dc:subject>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`
	xmpPayload := append([]byte("http://ns.adobe.com/xap/1.0/\x00"), []byte(xmpXML)...)
	withXMP := injectJPEGApp1(rawBuf.Bytes(), xmpPayload)

	photoPath := filepath.Join(dir, "xmp-shot.jpg")
	if err := os.WriteFile(photoPath, withXMP, 0644); err != nil {
		t.Fatal(err)
	}

	meta, err := ExtractMetadata(photoPath)
	if err != nil {
		t.Fatalf("ExtractMetadata: %v", err)
	}
	if meta.Width != 1200 || meta.Height != 800 {
		t.Errorf("expected 1200x800, got %dx%d", meta.Width, meta.Height)
	}
	if meta.Caption != "Boxhill Sunrise" {
		t.Errorf("expected Caption 'Boxhill Sunrise', got %q", meta.Caption)
	}
	if meta.Description != "Early morning mist over the hills" {
		t.Errorf("expected Description, got %q", meta.Description)
	}
	if meta.Location != "Surrey, UK" {
		t.Errorf("expected Location 'Surrey, UK', got %q", meta.Location)
	}
	if meta.Lens != "XF23mmF2 R WR" {
		t.Errorf("expected Lens 'XF23mmF2 R WR', got %q", meta.Lens)
	}
	if meta.DateTaken != "2026-05-23" {
		t.Errorf("expected DateTaken '2026-05-23', got %q", meta.DateTaken)
	}
	if len(meta.Tags) != 2 || meta.Tags[0] != "fujifilm" || meta.Tags[1] != "hike" {
		t.Errorf("expected tags [fujifilm hike], got %v", meta.Tags)
	}
}

func TestExtractMetadataPNGDimensions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.png")
	savePNG(t, path, image.NewRGBA(image.Rect(0, 0, 640, 480)))

	meta, err := ExtractMetadata(path)
	if err != nil {
		t.Fatalf("ExtractMetadata PNG: %v", err)
	}
	if meta.Width != 640 || meta.Height != 480 {
		t.Errorf("expected 640x480, got %dx%d", meta.Width, meta.Height)
	}
}

func TestMetadataFormatHelpers(t *testing.T) {
	if got := combineCamera("FUJIFILM", "X-E4"); got != "FUJIFILM X-E4" {
		t.Errorf("combineCamera = %q", got)
	}
	if got := combineCamera("Canon", "Canon EOS R5"); got != "Canon EOS R5" {
		t.Errorf("combineCamera dedup = %q", got)
	}
	if got := formatAperture(2.8); got != "f/2.8" {
		t.Errorf("formatAperture(2.8) = %q", got)
	}
	if got := formatAperture(2.0); got != "f/2" {
		t.Errorf("formatAperture(2.0) = %q", got)
	}
	if got := formatShutterRatio(1, 500); got != "1/500s" {
		t.Errorf("formatShutterRatio(1,500) = %q", got)
	}
	if got := formatShutterRatio(2, 1); got != "2s" {
		t.Errorf("formatShutterRatio(2,1) = %q", got)
	}
	if got := normalizeExifDate("2026:05:23 14:30:12"); got != "2026-05-23" {
		t.Errorf("normalizeExifDate = %q", got)
	}
}
