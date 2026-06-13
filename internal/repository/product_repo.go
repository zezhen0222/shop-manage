package repository

import (
	"context"

	"shop-manager/internal/model"
	"shop-manager/pkg/errcode"

	"gorm.io/gorm"
)

// ProductRepository defines the persistence interface for products.
type ProductRepository interface {
	Create(ctx context.Context, product *model.Product) error
	GetByID(ctx context.Context, id uint) (*model.Product, error)
	Update(ctx context.Context, product *model.Product) error
	List(ctx context.Context, page, pageSize int, status *string) ([]model.Product, int64, error)

	// DeductStock atomically decrements stock for multiple products within a transaction.
	// Uses WHERE stock >= ? guard to prevent overselling under concurrency (INV-11).
	// Returns ErrInsufficientStock if any product has insufficient stock.
	DeductStock(ctx context.Context, tx *gorm.DB, deductions map[uint]int) error

	// RestoreStock increments stock for multiple products within a transaction (used on order cancellation).
	RestoreStock(ctx context.Context, tx *gorm.DB, restores map[uint]int) error
}

type productRepo struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db: db}
}

func (r *productRepo) Create(ctx context.Context, product *model.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

func (r *productRepo) GetByID(ctx context.Context, id uint) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepo) Update(ctx context.Context, product *model.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

func (r *productRepo) List(ctx context.Context, page, pageSize int, status *string) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Product{})
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// DeductStock performs atomic stock deductions using UPDATE ... SET stock = stock - ? WHERE stock >= ?.
// The WHERE stock >= ? clause is the concurrency guard (INV-11): if RowsAffected == 0,
// it means another transaction already consumed the remaining stock.
func (r *productRepo) DeductStock(ctx context.Context, tx *gorm.DB, deductions map[uint]int) error {
	for productID, qty := range deductions {
		result := tx.WithContext(ctx).
			Model(&model.Product{}).
			Where("id = ? AND stock >= ?", productID, qty).
			Update("stock", gorm.Expr("stock - ?", qty))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errcode.ErrInsufficientStock
		}
	}
	return nil
}

// RestoreStock unconditionally increments stock (used for order cancellation rollback).
func (r *productRepo) RestoreStock(ctx context.Context, tx *gorm.DB, restores map[uint]int) error {
	for productID, qty := range restores {
		if err := tx.WithContext(ctx).
			Model(&model.Product{}).
			Where("id = ?", productID).
			Update("stock", gorm.Expr("stock + ?", qty)).Error; err != nil {
			return err
		}
	}
	return nil
}
