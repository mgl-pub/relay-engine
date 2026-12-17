package settings

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

const (
	DefaultCacheTTLSeconds int64 = 3600
	DefaultCacheMaxBytes int64 = 512 << 20
	MinCacheTTLSeconds int64 = 60
	MaxCacheTTLSeconds int64 = 30 * 24 * 60 * 60
	MinCacheMaxBytes int64 = 16 << 20
	MaxCacheMaxBytes int64 = 1 << 40
)

// Model is the singleton service-wide configuration persisted in SQLite.
type Model struct {
	ID uint `gorm:"primaryKey"`
	CacheTTLSeconds int64 `gorm:"not null;default:3600" json:"cache_ttl_seconds"`
	CacheMaxBytes int64 `gorm:"not null;default:536870912" json:"cache_max_bytes"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Input struct {
	CacheTTLSeconds int64 `json:"cache_ttl_seconds"`
	CacheMaxBytes int64 `json:"cache_max_bytes"`
}

type Store struct { db *gorm.DB }

func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) Get() (Model, error) {
	var row Model
	err := s.db.First(&row, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = Model{ID: 1, CacheTTLSeconds: DefaultCacheTTLSeconds, CacheMaxBytes: DefaultCacheMaxBytes}
		if err = s.db.Create(&row).Error; err != nil { return Model{}, err }
		return row, nil
	}
	return row, err
}

func (s *Store) Update(in Input) (Model, error) {
	if in.CacheTTLSeconds < MinCacheTTLSeconds || in.CacheTTLSeconds > MaxCacheTTLSeconds {
		return Model{}, errors.New("cache_ttl_seconds must be between 60 and 2592000")
	}
	if in.CacheMaxBytes < MinCacheMaxBytes || in.CacheMaxBytes > MaxCacheMaxBytes {
		return Model{}, errors.New("cache_max_bytes must be between 16 MiB and 1 TiB")
	}
	row, err := s.Get()
	if err != nil { return Model{}, err }
	row.CacheTTLSeconds = in.CacheTTLSeconds
	row.CacheMaxBytes = in.CacheMaxBytes
	if err = s.db.Save(&row).Error; err != nil { return Model{}, err }
	return row, nil
}
