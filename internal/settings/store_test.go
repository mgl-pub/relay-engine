package settings

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestStoreDefaultsAndUpdates(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:settings-test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil { t.Fatal(err) }
	if err := db.AutoMigrate(&Model{}); err != nil { t.Fatal(err) }
	store := NewStore(db)
	row, err := store.Get()
	if err != nil { t.Fatal(err) }
	if row.CacheTTLSeconds != DefaultCacheTTLSeconds || row.CacheMaxBytes != DefaultCacheMaxBytes {
		t.Fatalf("unexpected defaults: %+v", row)
	}
	row, err = store.Update(Input{CacheTTLSeconds: 7200, CacheMaxBytes: 256 << 20})
	if err != nil { t.Fatal(err) }
	if row.CacheTTLSeconds != 7200 || row.CacheMaxBytes != 256<<20 {
		t.Fatalf("unexpected updated settings: %+v", row)
	}
}

func TestStoreRejectsUnsafeCacheLimits(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:settings-validation?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil { t.Fatal(err) }
	if err := db.AutoMigrate(&Model{}); err != nil { t.Fatal(err) }
	store := NewStore(db)
	for _, input := range []Input{
		{CacheTTLSeconds: 59, CacheMaxBytes: DefaultCacheMaxBytes},
		{CacheTTLSeconds: MaxCacheTTLSeconds + 1, CacheMaxBytes: DefaultCacheMaxBytes},
		{CacheTTLSeconds: DefaultCacheTTLSeconds, CacheMaxBytes: MinCacheMaxBytes - 1},
		{CacheTTLSeconds: DefaultCacheTTLSeconds, CacheMaxBytes: MaxCacheMaxBytes + 1},
	} {
		if _, err := store.Update(input); err == nil {
			t.Errorf("expected invalid settings to fail: %+v", input)
		}
	}
}
