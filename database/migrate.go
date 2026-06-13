package database

import (
	"shop-manager/internal/model"

	"gorm.io/gorm"
)

// RunMigrations uses GORM AutoMigrate to create/update tables.
// This avoids the SQLite driver registration conflict between glebarez/sqlite and golang-migrate.
func RunMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Product{},
		&model.Order{},
		&model.OrderItem{},
		&model.InventoryLog{},
	)
}
