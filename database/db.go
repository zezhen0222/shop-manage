// Package database handles SQLite connection setup and schema migrations.
package database

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens a SQLite database with WAL mode and busy timeout for concurrent access.
func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// WAL mode allows concurrent reads while a write is in progress.
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	// busy_timeout makes SQLite retry instead of immediately failing on lock contention.
	sqlDB.Exec("PRAGMA busy_timeout=5000;")

	return db, nil
}
