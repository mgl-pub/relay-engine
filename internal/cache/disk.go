package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

const defaultMaxBytes int64 = 512 << 20

type Disk struct {
	dir string
	ttl time.Duration
	maxBytes int64
	mu sync.Mutex
	writes atomic.Uint64
}

func NewDisk(dir string, ttl time.Duration) (*Disk, error) {
	if dir == "" { return nil, errors.New("cache directory is required") }
	if ttl <= 0 { ttl = time.Hour }
	if err := os.MkdirAll(dir, 0750); err != nil { return nil, err }
	return &Disk{dir:dir, ttl:ttl, maxBytes:defaultMaxBytes}, nil
}

func (d *Disk) filename(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(d.dir, hex.EncodeToString(sum[:])+".cache")
}

func (d *Disk) Get(key string) ([]byte, bool) {
	name := d.filename(key)
	info, err := os.Stat(name)
	if err != nil { return nil, false }
	if time.Since(info.ModTime()) > d.ttl {
		_ = os.Remove(name)
		return nil, false
	}
	data, err := os.ReadFile(name)
	if err != nil { return nil, false }
	return data, true
}

func (d *Disk) Set(key string, data []byte) error {
	if len(data) == 0 || int64(len(data)) > d.maxBytes { return nil }
	d.mu.Lock()
	defer d.mu.Unlock()
	name := d.filename(key)
	tmp, err := os.CreateTemp(d.dir, ".relay-cache-*")
	if err != nil { return err }
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err = tmp.Write(data); err != nil { _ = tmp.Close(); return err }
	if err = tmp.Sync(); err != nil { _ = tmp.Close(); return err }
	if err = tmp.Close(); err != nil { return err }
	if err = os.Rename(tmpName, name); err != nil { return err }
	if d.writes.Add(1)%32 == 0 { d.pruneLocked() }
	return nil
}

func (d *Disk) pruneLocked() {
	entries, err := os.ReadDir(d.dir)
	if err != nil { return }
	type item struct { name string; size int64; mod time.Time }
	items := make([]item, 0, len(entries))
	var total int64
	for _, entry := range entries {
		if entry.IsDir() { continue }
		info, err := entry.Info()
		if err != nil { continue }
		if time.Since(info.ModTime()) > d.ttl {
			_ = os.Remove(filepath.Join(d.dir, entry.Name()))
			continue
		}
		items = append(items, item{name:entry.Name(),size:info.Size(),mod:info.ModTime()})
		total += info.Size()
	}
	if total <= d.maxBytes { return }
	sort.Slice(items, func(i,j int) bool { return items[i].mod.Before(items[j].mod) })
	for _, it := range items {
		if total <= d.maxBytes { break }
		_ = os.Remove(filepath.Join(d.dir,it.name))
		total -= it.size
	}
}
