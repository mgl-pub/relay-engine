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
	token, err := SignImageToken(m.ID, m.ImageSigningSecret, imageTokenPayload{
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
	token, err := SignImageToken(m.ID, m.ImageSigningSecret, imageTokenPayload{Width: 640, Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil { t.Fatal(err) }
	r := httptest.NewRequest("GET", "/images/photo.jpg?t="+token+"x", nil)
	if _, err := parseImageParams(m, r); err == nil { t.Fatal("modified token must be rejected") }
}

func TestParseImageParamsRejectsExpiredAndCrossMapTokens(t *testing.T) {
	secret := strings.Repeat("k", 32)
	m := filemap.Model{ID: 12, ImageEnabled: true, ImageSigningSecret: secret}
	expired, err := SignImageToken(m.ID, secret, imageTokenPayload{Width: 100, Expires: time.Now().Add(-time.Minute).Unix()})
	if err != nil { t.Fatal(err) }
	crossMap, err := SignImageToken(m.ID+1, secret, imageTokenPayload{Width: 100, Expires: time.Now().Add(time.Minute).Unix()})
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
		token, err := SignImageToken(m.ID, secret, payload)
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
