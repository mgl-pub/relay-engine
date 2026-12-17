package cache

import (
	"testing"
	"time"
)

func TestConfigureUpdatesTTLAndCapacity(t *testing.T) {
	d, err := NewDisk(t.TempDir(), time.Hour)
	if err != nil { t.Fatal(err) }
	if err := d.Configure(2*time.Hour, 128<<20); err != nil { t.Fatal(err) }
	d.configMu.RLock()
	ttl, maxBytes := d.ttl, d.maxBytes
	d.configMu.RUnlock()
	if ttl != 2*time.Hour || maxBytes != 128<<20 {
		t.Fatalf("unexpected cache configuration: ttl=%s max=%d", ttl, maxBytes)
	}
	if err := d.Configure(0, 128<<20); err == nil {
		t.Fatal("zero TTL must be rejected")
	}
	if err := d.Configure(time.Hour, 1); err == nil {
		t.Fatal("too-small cache capacity must be rejected")
	}
}
