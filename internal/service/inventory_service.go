package service

import (
	"context"
	"errors"

	"shop-manager/internal/model"
	"shop-manager/internal/repository"
	"shop-manager/pkg/errcode"

	"gorm.io/gorm"
)

// InventoryService handles stock-in, stock-out, and inventory log queries.
// Every stock change is recorded as an InventoryLog (INV-2).
type InventoryService struct {
	productRepo repository.ProductRepository
	logRepo     repository.InventoryLogRepository
	db          *gorm.DB
}

func NewInventoryService(db *gorm.DB, productRepo repository.ProductRepository, logRepo repository.InventoryLogRepository) *InventoryService {
	return &InventoryService{
		productRepo: productRepo,
		logRepo:     logRepo,
		db:          db,
	}
}

// StockIn increases product stock and creates an "in" audit log within a transaction.
func (s *InventoryService) StockIn(ctx context.Context, productID uint, quantity int, note string) error {
	_, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.ErrProductNotFound
		}
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Product{}).Where("id = ?", productID).
			Update("stock", gorm.Expr("stock + ?", quantity)).Error; err != nil {
			return err
		}
		log := &model.InventoryLog{
			ProductID: productID,
			Type:      "in",
			Quantity:  quantity,
			Note:      note,
		}
		return s.logRepo.Create(ctx, tx, log)
	})
}

// StockOut decreases product stock with a double-check guard:
// 1. Pre-check: product.Stock >= quantity (fast fail for obvious cases)
// 2. Atomic UPDATE ... WHERE stock >= ? (concurrency guard, INV-11)
// If the atomic UPDATE fails (RowsAffected==0), stock changed between check and update.
func (s *InventoryService) StockOut(ctx context.Context, productID uint, quantity int, note string) error {
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.ErrProductNotFound
		}
		return err
	}
	if product.Stock < quantity {
		return errcode.ErrInsufficientStock
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.Product{}).
			Where("id = ? AND stock >= ?", productID, quantity).
			Update("stock", gorm.Expr("stock - ?", quantity))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errcode.ErrInsufficientStock
		}
		log := &model.InventoryLog{
			ProductID: productID,
			Type:      "out",
			Quantity:  quantity,
			Note:      note,
		}
		return s.logRepo.Create(ctx, tx, log)
	})
}

// GetProductLogs returns paginated inventory logs for a product, newest first.
func (s *InventoryService) GetProductLogs(ctx context.Context, productID uint, page, pageSize int) ([]model.InventoryLog, int64, error) {
	return s.logRepo.ListByProductID(ctx, productID, page, pageSize)
}
