package repository

import (
	"context"
	"time"

	"shop-manager/internal/model"

	"gorm.io/gorm"
)

// TopProductResult is a read-model DTO for the top-products aggregation query.
type TopProductResult struct {
	ProductID uint   `json:"product_id"`
	Name      string `json:"name"`
	TotalSold int    `json:"total_sold"`
}

// StatsRepository defines read-only aggregation queries for business analytics.
type StatsRepository interface {
	// Revenue sums total_amount for orders matching the given statuses and time range.
	Revenue(ctx context.Context, start, end time.Time, statuses []string) (int64, error)

	// TopProducts returns products ranked by total quantity sold, excluding cancelled orders.
	TopProducts(ctx context.Context, limit int) ([]TopProductResult, error)

	// LowStockProducts returns active products where stock <= threshold (inventory alert).
	LowStockProducts(ctx context.Context, threshold int) ([]model.Product, error)
}

type statsRepo struct {
	db *gorm.DB
}

func NewStatsRepository(db *gorm.DB) StatsRepository {
	return &statsRepo{db: db}
}

func (r *statsRepo) Revenue(ctx context.Context, start, end time.Time, statuses []string) (int64, error) {
	var total int64
	query := r.db.WithContext(ctx).Model(&model.Order{}).Where("status IN ?", statuses)
	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}
	if err := query.Select("COALESCE(SUM(total_amount), 0)").Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// TopProducts joins order_items with orders to aggregate sales, filtering out cancelled orders.
func (r *statsRepo) TopProducts(ctx context.Context, limit int) ([]TopProductResult, error) {
	var results []TopProductResult
	err := r.db.WithContext(ctx).
		Table("order_items").
		Select("order_items.product_id, order_items.product_name as name, SUM(order_items.quantity) as total_sold").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("orders.status != ?", model.OrderStatusCancelled).
		Group("order_items.product_id, order_items.product_name").
		Order("total_sold DESC").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

// LowStockProducts returns active products at or below the threshold (<=, not <), per the inventory-alert spec.
func (r *statsRepo) LowStockProducts(ctx context.Context, threshold int) ([]model.Product, error) {
	var products []model.Product
	err := r.db.WithContext(ctx).
		Where("stock <= ? AND status = ?", threshold, model.ProductStatusActive).
		Find(&products).Error
	return products, err
}
