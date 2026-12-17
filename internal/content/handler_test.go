package content

import (
	"net/http"
	"net/http/httptest"
	"time"
	"testing"

	"github.com/mgl-pub/relay-engine/internal/filemap"
)

func TestCacheKeySeparatesAuthorizationTokens(t *testing.T) {
	h := &Handler{}
	m := filemap.Model{ID: 7, BackendURL: "http://backend"}
	r1 := httptest.NewRequest("GET", "/images/a.jpg?w=320", nil)
	r2 := httptest.NewRequest("GET", "/images/a.jpg?w=320", nil)
	r1.Header.Set("Authorization", "Bearer user-one")
	r2.Header.Set("Authorization", "Bearer user-two")
	if h.cacheKey(m, r1, imageParams{}) == h.cacheKey(m, r2, imageParams{}) {
		t.Fatal("different authorization tokens must not share a cache key")
	}
}

func TestCacheKeySeparatesCustomHeaderTokens(t *testing.T) {
	h := &Handler{}
	m := filemap.Model{ID: 8, AuthMode: "jwt", TokenSource: "header", TokenHeader: "X-Access-Token"}
	r1 := httptest.NewRequest("GET", "/images/a.jpg?w=320", nil)
	r2 := httptest.NewRequest("GET", "/images/a.jpg?w=320", nil)
	r1.Header.Set("X-Access-Token", "user-one")
	r2.Header.Set("X-Access-Token", "user-two")
	if h.cacheKey(m, r1, imageParams{}) == h.cacheKey(m, r2, imageParams{}) {
		t.Fatal("different custom header tokens must not share a cache key")
	}
}

func TestCacheKeySeparatesCookieTokens(t *testing.T) {
	h := &Handler{}
	m := filemap.Model{ID: 9, AuthMode: "jwt", TokenSource: "cookie", TokenCookie: "access_token"}
	r1 := httptest.NewRequest("GET", "/images/a.jpg?w=320", nil)
	r2 := httptest.NewRequest("GET", "/images/a.jpg?w=320", nil)
	r1.AddCookie(&http.Cookie{Name: "access_token", Value: "user-one"})
	r2.AddCookie(&http.Cookie{Name: "access_token", Value: "user-two"})
	if h.cacheKey(m, r1, imageParams{}) == h.cacheKey(m, r2, imageParams{}) {
		t.Fatal("different cookie tokens must not share a cache key")
	}
}

func TestCacheKeyReusesEquivalentEncryptedImageTokens(t *testing.T) {
	m := filemap.Model{ID: 42, ImageFormat: "original", ImageQuality: 82, ImageSigningSecret: "01234567890123456789012345678901"}
	payload := imageTokenPayload{Width: 320, Height: 320, Quality: 80, Format: "webp", Fit: "cover", Expires: time.Now().Add(time.Minute).Unix()}
	token1, err := signImageToken(m.ID, m.ImageSigningSecret, payload)
	if err != nil { t.Fatal(err) }
	token2, err := signImageToken(m.ID, m.ImageSigningSecret, payload)
	if err != nil { t.Fatal(err) }
	if token1 == token2 { t.Fatal("AES-GCM tokens should use independent nonces") }
	r1 := httptest.NewRequest("GET", "/images/avatar.jpg?t="+token1, nil)
	r2 := httptest.NewRequest("GET", "/images/avatar.jpg?t="+token2, nil)
	p1, err := parseImageParams(m, r1); if err != nil { t.Fatal(err) }
	p2, err := parseImageParams(m, r2); if err != nil { t.Fatal(err) }
	h := &Handler{}
	if h.cacheKey(m, r1, p1) != h.cacheKey(m, r2, p2) {
		t.Fatal("equivalent transforms should share the same cache key")
	}
}
