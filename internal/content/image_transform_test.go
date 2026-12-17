package content

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"net/http/httptest"
	"testing"

	"github.com/h2non/bimg"
	"github.com/mgl-pub/relay-engine/internal/filemap"
)

func testJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 80, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestTransformRotate90(t *testing.T) {
	input := testJPEG(t, 120, 80)
	h := &Handler{}
	m := filemap.Model{
		ID: 1, ImageEnabled: true, ImageQuality: 82, ImageFormat: "original",
		ImageAllowedFormats: []string{"jpeg"}, ImageStripMetadata: true,
	}
	req := httptest.NewRequest("GET", "/images/rotate.jpg", nil)
	rec := httptest.NewRecorder()
	h.transform(rec, req, input, "", m, imageParams{
		Width: 80, Height: 120, Quality: 82, Format: "jpeg",
		Fit: "inside", Rotate: 90, Requested: true,
	})
	if rec.Code != 200 {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	meta, err := bimg.Metadata(rec.Body.Bytes())
	if err != nil { t.Fatal(err) }
	if meta.Size.Width != 80 || meta.Size.Height != 120 {
		t.Fatalf("rotated dimensions = %dx%d, want 80x120", meta.Size.Width, meta.Size.Height)
	}
}

func TestTransformSourceCoordinateCrop(t *testing.T) {
	input := testJPEG(t, 120, 80)
	h := &Handler{}
	m := filemap.Model{
		ID: 2, ImageEnabled: true, ImageQuality: 82, ImageFormat: "original",
		ImageAllowedFormats: []string{"jpeg"}, ImageStripMetadata: true,
	}
	req := httptest.NewRequest("GET", "/images/crop.jpg", nil)
	rec := httptest.NewRecorder()
	h.transform(rec, req, input, "", m, imageParams{
		Width: 50, Height: 30, Quality: 82, Format: "jpeg", Fit: "inside",
		CropX: 10, CropY: 20, CropW: 50, CropH: 30, Requested: true,
	})
	if rec.Code != 200 {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	meta, err := bimg.Metadata(rec.Body.Bytes())
	if err != nil { t.Fatal(err) }
	if meta.Size.Width != 50 || meta.Size.Height != 30 {
		t.Fatalf("cropped dimensions = %dx%d, want 50x30", meta.Size.Width, meta.Size.Height)
	}
}

func TestTransformRejectsDisallowedInputFormat(t *testing.T) {
	input := testJPEG(t, 40, 40)
	h := &Handler{}
	m := filemap.Model{
		ID: 3, ImageEnabled: true, ImageQuality: 82, ImageFormat: "original",
		ImageAllowedFormats: []string{"png"}, ImageStripMetadata: true,
	}
	req := httptest.NewRequest("GET", "/images/not-allowed.jpg", nil)
	rec := httptest.NewRecorder()
	h.transform(rec, req, input, "", m, imageParams{Requested: true, Fit: "inside"})
	if rec.Code != 415 {
		t.Fatalf("status = %d, want 415", rec.Code)
	}
}
