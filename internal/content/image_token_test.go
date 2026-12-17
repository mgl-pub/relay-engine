package content

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/h2non/bimg"
	"github.com/mgl-pub/relay-engine/internal/filemap"
)

func TestParseImageParamsAcceptsSignedOpaqueToken(t *testing.T) {
	m := filemap.Model{ID: 12, ImageEnabled: true, ImageFormat: "webp", ImageQuality: 80, ImageSigningSecret: strings.Repeat("s", 32)}
	token, err := signImageToken(m.ID, m.ImageSigningSecret, imageTokenPayload{
		Width: 640, Height: 480, Quality: 75, Format: "avif", Fit: "cover", Position: "smart",
		Expires: time.Now().Add(5 * time.Minute).Unix(),
	})
	if err != nil { t.Fatal(err) }
	r := httptest.NewRequest("GET", "/images/photo.jpg?t="+token, nil)
	got, err := parseImageParams(m, r)
	if err != nil { t.Fatal(err) }
	if !got.Requested || got.Width != 640 || got.Height != 480 || got.Quality != 75 || got.Format != "avif" || got.Fit != "cover" || got.Position != "smart" {
		t.Fatalf("unexpected parsed image params: %+v", got)
	}
}

func TestParseImageParamsRejectsUnsignedOrModifiedInput(t *testing.T) {
	m := filemap.Model{ID: 12, ImageEnabled: true, ImageFormat: "webp", ImageQuality: 80, ImageSigningSecret: strings.Repeat("s", 32)}
	for _, raw := range []string{
		"/images/photo.jpg?w=640",
		"/images/photo.jpg?t=not-a-token",
	} {
		r := httptest.NewRequest("GET", raw, nil)
		if _, err := parseImageParams(m, r); err == nil { t.Errorf("expected %q to be rejected", raw) }
	}
	token, err := signImageToken(m.ID, m.ImageSigningSecret, imageTokenPayload{Width: 640, Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil { t.Fatal(err) }
	r := httptest.NewRequest("GET", "/images/photo.jpg?t="+token+"x", nil)
	if _, err := parseImageParams(m, r); err == nil { t.Fatal("modified token must be rejected") }
}

func TestParseImageParamsRejectsExpiredAndCrossMapTokens(t *testing.T) {
	secret := strings.Repeat("k", 32)
	m := filemap.Model{ID: 12, ImageEnabled: true, ImageSigningSecret: secret}
	expired, err := signImageToken(m.ID, secret, imageTokenPayload{Width: 100, Expires: time.Now().Add(-time.Minute).Unix()})
	if err != nil { t.Fatal(err) }
	crossMap, err := signImageToken(m.ID+1, secret, imageTokenPayload{Width: 100, Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil { t.Fatal(err) }
	for _, token := range []string{expired, crossMap} {
		r := httptest.NewRequest("GET", "/images/a.jpg?t="+token, nil)
		if _, err := parseImageParams(m, r); err == nil { t.Errorf("expected token %q to be rejected", token) }
	}
}

func TestParseImageParamsEnforcesPixelAndFitLimits(t *testing.T) {
	secret := strings.Repeat("k", 32)
	m := filemap.Model{ID: 2, ImageEnabled: true, ImageSigningSecret: secret}
	for _, payload := range []imageTokenPayload{
		{Width: 4096, Height: 4096, Expires: time.Now().Add(time.Minute).Unix()},
		{Width: 400, Fit: "cover", Expires: time.Now().Add(time.Minute).Unix()},
		{Width: 100, Fit: "nonsense", Expires: time.Now().Add(time.Minute).Unix()},
	} {
		token, err := signImageToken(m.ID, secret, payload)
		if err != nil { t.Fatal(err) }
		r := httptest.NewRequest("GET", "/images/a.jpg?t="+token, nil)
		if _, err := parseImageParams(m, r); err == nil { t.Errorf("expected invalid payload %+v to be rejected", payload) }
	}
}

func TestNegotiateImageTypeHonorsQualityWeights(t *testing.T) {
	if got := negotiateImageType("image/avif;q=0, image/webp;q=0.8", bimg.JPEG); got != bimg.WEBP {
		t.Fatalf("got %v, want webp", got)
	}
	if got := negotiateImageType("image/avif;q=0.5, image/webp;q=0.9", bimg.JPEG); got != bimg.WEBP {
		t.Fatalf("got %v, want webp", got)
	}
	if got := negotiateImageType("image/avif;q=0.9, image/webp;q=0.4", bimg.JPEG); got != bimg.AVIF {
		t.Fatalf("got %v, want avif", got)
	}
}

func TestEstimateOutputSizeCapsSingleAxisResize(t *testing.T) {
	w, h := estimateOutputSize(40000, 1000, 0, 4096, "outside")
	if w <= 4096 || h != 4096 {
		t.Fatalf("expected an oversized estimated output, got %dx%d", w, h)
	}
	if int64(w)*int64(h) <= 16_000_000 {
		t.Fatalf("expected output pixel limit to be exceeded, got %dx%d", w, h)
	}
	w, h = estimateOutputSize(4000, 3000, 800, 0, "inside")
	if w != 800 || h != 600 {
		t.Fatalf("unexpected aspect-preserving output: %dx%d", w, h)
	}
	w, h = estimateOutputSize(4000, 3000, 800, 800, "contain")
	if w != 800 || h != 800 {
		t.Fatalf("contain should use the target canvas: %dx%d", w, h)
	}
}

func TestImageMaxAgeNeverOutlivesToken(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	if got := imageMaxAge(imageParams{Expires: now.Add(5 * time.Minute).Unix()}, now); got != 300 {
		t.Fatalf("got max-age %d, want 300", got)
	}
	if got := imageMaxAge(imageParams{Expires: now.Add(2 * time.Hour).Unix()}, now); got != 3600 {
		t.Fatalf("got max-age %d, want 3600", got)
	}
	if got := imageMaxAge(imageParams{Expires: now.Add(-time.Minute).Unix()}, now); got != 0 {
		t.Fatalf("got max-age %d, want 0", got)
	}
}


func TestParseImageParamsSupportsAdvancedTransforms(t *testing.T) {
	secret := strings.Repeat("z", 32)
	m := filemap.Model{ID: 77, ImageEnabled: true, ImageSigningSecret: secret}
	token, err := signImageToken(m.ID, secret, imageTokenPayload{
		Rotate: 90, Flip: true, Flop: true,
		CropX: 12, CropY: 24, CropW: 640, CropH: 480,
		Trim: true, Expires: time.Now().Add(time.Minute).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/images/source.jpg?t="+token, nil)
	got, err := parseImageParams(m, req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Rotate != 90 || !got.Flip || !got.Flop || got.CropX != 12 ||
		got.CropY != 24 || got.CropW != 640 || got.CropH != 480 || !got.Trim {
		t.Fatalf("advanced transform payload mismatch: %+v", got)
	}
}

func TestParseImageParamsRejectsInvalidAdvancedTransforms(t *testing.T) {
	secret := strings.Repeat("z", 32)
	m := filemap.Model{ID: 77, ImageEnabled: true, ImageSigningSecret: secret}
	for _, payload := range []imageTokenPayload{
		{Rotate: 45, Expires: time.Now().Add(time.Minute).Unix()},
		{CropX: 10, CropY: 10, CropW: 100, Expires: time.Now().Add(time.Minute).Unix()},
		{CropX: 8190, CropY: 0, CropW: 10, CropH: 10, Expires: time.Now().Add(time.Minute).Unix()},
	} {
		token, err := signImageToken(m.ID, secret, payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("GET", "/images/source.jpg?t="+token, nil)
		if _, err := parseImageParams(m, req); err == nil {
			t.Errorf("expected invalid transform to be rejected: %+v", payload)
		}
	}
}

func TestParseImageParamsResolvesNamedPreset(t *testing.T) {
	secret := strings.Repeat("p", 32)
	m := filemap.Model{
		ID: 88, ImageEnabled: true, ImageSigningSecret: secret,
		ImagePresets: []filemap.ImagePreset{{
			Name: "avatar", Width: 256, Height: 256, Quality: 82,
			Format: "webp", Fit: "cover", Position: "smart", Rotate: 90,
		}},
	}
	token, err := signImageToken(m.ID, secret, imageTokenPayload{
		Preset: "avatar", Expires: time.Now().Add(time.Minute).Unix(),
	})
	if err != nil { t.Fatal(err) }
	req := httptest.NewRequest("GET", "/images/source.jpg?t="+token, nil)
	got, err := parseImageParams(m, req)
	if err != nil { t.Fatal(err) }
	if got.Preset != "avatar" || got.Width != 256 || got.Height != 256 ||
		got.Quality != 82 || got.Format != "webp" || got.Fit != "cover" ||
		got.Position != "smart" || got.Rotate != 90 {
		t.Fatalf("unexpected resolved preset: %+v", got)
	}
}

func TestParseImageParamsRejectsUnknownPreset(t *testing.T) {
	secret := strings.Repeat("p", 32)
	m := filemap.Model{ID: 88, ImageEnabled: true, ImageSigningSecret: secret}
	token, err := signImageToken(m.ID, secret, imageTokenPayload{
		Preset: "missing", Expires: time.Now().Add(time.Minute).Unix(),
	})
	if err != nil { t.Fatal(err) }
	req := httptest.NewRequest("GET", "/images/source.jpg?t="+token, nil)
	if _, err := parseImageParams(m, req); err == nil {
		t.Fatal("unknown preset must be rejected")
	}
}
