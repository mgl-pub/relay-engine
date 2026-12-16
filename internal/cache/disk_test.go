package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiskCacheRoundTrip(t *testing.T) {
	c, err := NewDisk(t.TempDir(), time.Hour)
	if err != nil { t.Fatal(err) }
	if err := c.Set("image|w=320", []byte("transformed-image")); err != nil { t.Fatal(err) }
	got, ok := c.Get("image|w=320")
	if !ok { t.Fatal("expected cache hit") }
	if string(got) != "transformed-image" { t.Fatalf("unexpected cache data: %q", got) }
}

func TestDiskCacheExpires(t *testing.T) {
	dir := t.TempDir()
	c, err := NewDisk(dir, time.Minute)
	if err != nil { t.Fatal(err) }
	if err := c.Set("old", []byte("expired")); err != nil { t.Fatal(err) }
	name := c.filename("old")
	old := time.Now().Add(-2*time.Minute)
	if err := os.Chtimes(name, old, old); err != nil { t.Fatal(err) }
	if _, ok := c.Get("old"); ok { t.Fatal("expected expired cache miss") }
	if _, err := os.Stat(filepath.Clean(name)); !os.IsNotExist(err) { t.Fatal("expired cache file should be removed") }
}
