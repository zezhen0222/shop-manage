package repository

import (
	"context"

	"shop-manager/internal/model"

	"gorm.io/gorm"
)

// InventoryLogRepository defines the persistence interface for inventory audit logs.
type InventoryLogRepository interface {
	// Create inserts a single inventory log record within a transaction.
	Create(ctx context.Context, tx *gorm.DB, log *model.InventoryLog) error

	// CreateBatch inserts multiple inventory log records in one INSERT (for order creation).
	CreateBatch(ctx context.Context, tx *gorm.DB, logs []model.InventoryLog) error

	// ListByProductID returns paginated logs for a product, newest first.
	ListByProductID(ctx context.Context, productID uint, page, pageSize int) ([]model.InventoryLog, int64, error)
}

type inventoryLogRepo struct {
	db *gorm.DB
}

func NewInventoryLogRepository(db *gorm.DB) InventoryLogRepository {
	return &inventoryLogRepo{db: db}
}

func (r *inventoryLogRepo) Create(ctx context.Context, tx *gorm.DB, log *model.InventoryLog) error {
	return tx.WithContext(ctx).Create(log).Error
}

// CreateBatch uses GORM's batch create for efficiency when an order has multiple items.
func (r *inventoryLogRepo) CreateBatch(ctx context.Context, tx *gorm.DB, logs []model.InventoryLog) error {
	if len(logs) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&logs).Error
}

func (r *inventoryLogRepo) ListByProductID(ctx context.Context, productID uint, page, pageSize int) ([]model.InventoryLog, int64, error) {
	var logs []model.InventoryLog
	var total int64

	query := r.db.WithContext(ctx).Model(&model.InventoryLog{}).Where("product_id = ?", productID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	// Secondary sort by id DESC ensures deterministic ordering when created_at is identical.
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC, id DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
