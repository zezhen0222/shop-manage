package repository

import (
	"context"
	"time"

	"shop-manager/internal/model"

	"gorm.io/gorm"
)

// OrderRepository defines the persistence interface for orders and their items.
type OrderRepository interface {
	Create(ctx context.Context, tx *gorm.DB, order *model.Order) error
	CreateItems(ctx context.Context, tx *gorm.DB, items []model.OrderItem) error
	GetByID(ctx context.Context, id uint) (*model.Order, error)
	UpdateStatus(ctx context.Context, tx *gorm.DB, orderID uint, status string) error
	List(ctx context.Context, page, pageSize int, status string, startTime, endTime time.Time) ([]model.Order, int64, error)
	GetItemsByOrderID(ctx context.Context, orderID uint) ([]model.OrderItem, error)
}

type orderRepo struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepo{db: db}
}

func (r *orderRepo) Create(ctx context.Context, tx *gorm.DB, order *model.Order) error {
	return tx.WithContext(ctx).Create(order).Error
}

// CreateItems batch-inserts order line items within a transaction.
func (r *orderRepo) CreateItems(ctx context.Context, tx *gorm.DB, items []model.OrderItem) error {
	if len(items) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&items).Error
}

// GetByID preloads Items so the order is returned with full line-item details.
func (r *orderRepo) GetByID(ctx context.Context, id uint) (*model.Order, error) {
	var order model.Order
	if err := r.db.WithContext(ctx).Preload("Items").First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepo) UpdateStatus(ctx context.Context, tx *gorm.DB, orderID uint, status string) error {
	return tx.WithContext(ctx).Model(&model.Order{}).Where("id = ?", orderID).Update("status", status).Error
}

func (r *orderRepo) List(ctx context.Context, page, pageSize int, status string, startTime, endTime time.Time) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Order{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if !startTime.IsZero() {
		query = query.Where("created_at >= ?", startTime)
	}
	if !endTime.IsZero() {
		query = query.Where("created_at <= ?", endTime)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *orderRepo) GetItemsByOrderID(ctx context.Context, orderID uint) ([]model.OrderItem, error) {
	var items []model.OrderItem
	if err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}
