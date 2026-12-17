package content

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mgl-pub/relay-engine/internal/filemap"
)

func TestServeLocalCannotFollowSymlinkOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("outside-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, "leak.txt")); err != nil {
		t.Fatal(err)
	}

	h := &Handler{}
	req := httptest.NewRequest(http.MethodGet, "/assets/leak.txt", nil)
	rec := httptest.NewRecorder()
	h.serveLocal(rec, req, filemap.Model{LocalRoot: root}, "/leak.txt", imageParams{})

	if strings.Contains(rec.Body.String(), "outside-secret") {
		t.Fatal("local mapping exposed a file through an external symlink")
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
