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
	configMu sync.RWMutex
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
	d.configMu.RLock()
	ttl := d.ttl
	d.configMu.RUnlock()
	if time.Since(info.ModTime()) > ttl {
		_ = os.Remove(name)
		return nil, false
	}
	data, err := os.ReadFile(name)
	if err != nil { return nil, false }
	return data, true
}

func (d *Disk) Set(key string, data []byte) error {
	if len(data) == 0 { return nil }
	d.mu.Lock()
	defer d.mu.Unlock()
	d.configMu.RLock()
	maxBytes := d.maxBytes
	d.configMu.RUnlock()
	if int64(len(data)) > maxBytes { return nil }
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
	d.configMu.RLock()
	ttl, maxBytes := d.ttl, d.maxBytes
	d.configMu.RUnlock()
	entries, err := os.ReadDir(d.dir)
	if err != nil { return }
	type item struct { name string; size int64; mod time.Time }
	items := make([]item, 0, len(entries))
	var total int64
	for _, entry := range entries {
		if entry.IsDir() { continue }
		info, err := entry.Info()
		if err != nil { continue }
		if time.Since(info.ModTime()) > ttl {
			_ = os.Remove(filepath.Join(d.dir, entry.Name()))
			continue
		}
		items = append(items, item{name:entry.Name(),size:info.Size(),mod:info.ModTime()})
		total += info.Size()
	}
	if total <= maxBytes { return }
	sort.Slice(items, func(i,j int) bool { return items[i].mod.Before(items[j].mod) })
	for _, it := range items {
		if total <= maxBytes { break }
		_ = os.Remove(filepath.Join(d.dir,it.name))
		total -= it.size
	}
}


// Configure updates the cache policy atomically and immediately prunes entries
// that exceed the new TTL or capacity.
func (d *Disk) Configure(ttl time.Duration, maxBytes int64) error {
	if ttl < time.Minute || ttl > 30*24*time.Hour {
		return errors.New("cache TTL must be between 1 minute and 30 days")
	}
	if maxBytes < 16<<20 || maxBytes > 1<<40 {
		return errors.New("cache capacity must be between 16 MiB and 1 TiB")
	}
	d.mu.Lock()
	d.configMu.Lock()
	d.ttl, d.maxBytes = ttl, maxBytes
	d.configMu.Unlock()
	d.pruneLocked()
	d.mu.Unlock()
	return nil
}
