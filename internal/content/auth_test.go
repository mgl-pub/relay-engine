package content

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"strings"

	"github.com/mgl-pub/relay-engine/internal/filemap"
)

func TestExtractTokenFromSources(t *testing.T) {
	tests := []struct {
		name string
		mapping filemap.Model
		requestWith func() *http.Request
		want string
	}{
		{
			name: "bearer",
			mapping: filemap.Model{TokenSource: "bearer"},
			requestWith: func() *http.Request { r:=httptest.NewRequest("GET","/",nil); r.Header.Set("Authorization","bEaReR abc123"); return r },
			want: "abc123",
		},
		{
			name: "custom header raw token",
			mapping: filemap.Model{TokenSource: "header",TokenHeader:"X-Access-Token"},
			requestWith: func() *http.Request { r:=httptest.NewRequest("GET","/",nil); r.Header.Set("X-Access-Token","abc123"); return r },
			want: "abc123",
		},
		{
			name: "custom header bearer token",
			mapping: filemap.Model{TokenSource: "header",TokenHeader:"X-Access-Token"},
			requestWith: func() *http.Request { r:=httptest.NewRequest("GET","/",nil); r.Header.Set("X-Access-Token","Bearer abc123"); return r },
			want: "abc123",
		},
		{
			name: "cookie",
			mapping: filemap.Model{TokenSource: "cookie",TokenCookie:"access_token"},
			requestWith: func() *http.Request { r:=httptest.NewRequest("GET","/",nil); r.AddCookie(&http.Cookie{Name:"access_token",Value:"abc123"}); return r },
			want: "abc123",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name,func(t *testing.T) {
			got,err:=extractToken(tt.mapping,tt.requestWith())
			if err!=nil { t.Fatalf("extractToken returned error: %v",err) }
			if got!=tt.want { t.Fatalf("extractToken = %q, want %q",got,tt.want) }
		})
	}
}

func TestExtractTokenRejectsMalformedBearer(t *testing.T) {
	r:=httptest.NewRequest("GET","/",nil)
	r.Header.Set("Authorization","Bearer")
	if _,err:=extractToken(filemap.Model{TokenSource:"bearer"},r);err==nil {
		t.Fatal("expected malformed bearer header to be rejected")
	}
}

func TestExtractTokenRejectsOversizedCredentials(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+strings.Repeat("a", (16<<10)+1))
	if _, err := extractToken(filemap.Model{TokenSource:"bearer"}, r); err == nil {
		t.Fatal("expected oversized token to be rejected")
	}
}
