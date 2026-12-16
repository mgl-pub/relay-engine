package content

import (
	"net/http"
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
	if h.cacheKey(m, r1) == h.cacheKey(m, r2) {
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
	if h.cacheKey(m, r1) == h.cacheKey(m, r2) {
		t.Fatal("different cookie tokens must not share a cache key")
	}
}
