package content

import (
	"net/http/httptest"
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
	if h.cacheKey(m, r1) == h.cacheKey(m, r2) {
		t.Fatal("different authorization tokens must not share a cache key")
	}
}

func TestAuthenticatedImageResponseIsPrivate(t *testing.T) {
	h := &Handler{}
	rec := httptest.NewRecorder()
	h.writeImage(rec, []byte("test"), "MISS", true)
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600" {
		t.Fatalf("unexpected Cache-Control: %q", got)
	}
	if got := rec.Header().Get("Vary"); got != "Accept, Authorization" {
		t.Fatalf("unexpected Vary: %q", got)
	}
}
