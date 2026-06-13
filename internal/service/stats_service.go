package service

import (
	"context"
	"time"

	"shop-manager/internal/model"
	"shop-manager/internal/repository"
	"shop-manager/pkg/errcode"
)

// StatsService provides business analytics: revenue, top products, and inventory alerts.
type StatsService struct {
	repo repository.StatsRepository
}

func NewStatsService(repo repository.StatsRepository) *StatsService {
	return &StatsService{repo: repo}
}

// GetRevenue returns the sum of total_amount for non-cancelled orders (paid/shipped/completed).
// Returns ErrInvalidTimeRange when both start and end are provided and start is after end.
func (s *StatsService) GetRevenue(ctx context.Context, start, end time.Time) (int64, error) {
	if !start.IsZero() && !end.IsZero() && start.After(end) {
		return 0, errcode.ErrInvalidTimeRange
	}
	statuses := []string{"paid", "shipped", "completed"}
	return s.repo.Revenue(ctx, start, end, statuses)
}

// GetTopProducts returns products ranked by total quantity sold, excluding cancelled orders.
// limit is clamped to [1, 100], defaulting to 10.
func (s *StatsService) GetTopProducts(ctx context.Context, limit int) ([]repository.TopProductResult, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	return s.repo.TopProducts(ctx, limit)
}

// GetLowStockProducts returns active products where stock <= threshold (inventory alert).
func (s *StatsService) GetLowStockProducts(ctx context.Context, threshold int) ([]model.Product, error) {
	return s.repo.LowStockProducts(ctx, threshold)
}
