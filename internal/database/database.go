package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/mgl-pub/relay-engine/internal/filemap"
	"github.com/mgl-pub/relay-engine/internal/settings"
)

func Open(path string) (*gorm.DB,error) {
	db,err:=gorm.Open(sqlite.Open(path+"?_busy_timeout=5000&_journal_mode=WAL"),&gorm.Config{})
	if err!=nil{return nil,err}
	if err=db.AutoMigrate(&filemap.Model{}, &settings.Model{});err!=nil{return nil,err}
	return db,nil
}
