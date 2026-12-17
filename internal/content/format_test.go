package content

import (
	"testing"

	"github.com/mgl-pub/relay-engine/internal/filemap"
)

func TestSourceFormatAllowlist(t *testing.T) {
	if !isAllowedSourceFormat("jpeg", nil) || !isAllowedSourceFormat("webp", nil) {
		t.Fatal("empty legacy policy should use the secure supported defaults")
	}
	if isAllowedSourceFormat("gif", nil) || isAllowedSourceFormat("svg", nil) {
		t.Fatal("unsupported formats must not be accepted by default")
	}
	if !isAllowedSourceFormat("png", []string{"png", "webp"}) {
		t.Fatal("configured format should be accepted")
	}
	if isAllowedSourceFormat("jpeg", []string{"png", "webp"}) {
		t.Fatal("format omitted from the File Map allowlist must be rejected")
	}
	if !isAllowedSourceFormat("avif", filemap.DefaultImageAllowedFormats()) {
		t.Fatal("AVIF should be included in the default allowlist")
	}
}
