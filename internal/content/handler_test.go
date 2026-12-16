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
