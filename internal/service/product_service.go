package service

import (
	"context"
	"errors"

	"shop-manager/internal/model"
	"shop-manager/internal/repository"
	"shop-manager/pkg/errcode"

	"gorm.io/gorm"
)

// ProductService handles product CRUD operations.
// "Delete" sets status to inactive (soft delist), no physical deletion.
type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// CreateProduct inserts a new product with status=active.
func (s *ProductService) CreateProduct(ctx context.Context, req model.CreateProductReq) (*model.Product, error) {
	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Status:      model.ProductStatusActive,
	}
	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

// GetProduct returns a product by ID, or ErrProductNotFound.
func (s *ProductService) GetProduct(ctx context.Context, id uint) (*model.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

// UpdateProduct applies partial updates — only non-nil fields in req are changed.
func (s *ProductService) UpdateProduct(ctx context.Context, id uint, req model.UpdateProductReq) (*model.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ErrProductNotFound
		}
		return nil, err
	}
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Status != nil {
		product.Status = *req.Status
	}
	if err := s.repo.Update(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

// DeleteProduct delists a product by setting its status to inactive (no physical deletion).
func (s *ProductService) DeleteProduct(ctx context.Context, id uint) error {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.ErrProductNotFound
		}
		return err
	}
	product.Status = model.ProductStatusInactive
	return s.repo.Update(ctx, product)
}

// ListProducts returns a paginated, optionally filtered product list.
func (s *ProductService) ListProducts(ctx context.Context, page, pageSize int, status *string) ([]model.Product, int64, error) {
	return s.repo.List(ctx, page, pageSize, status)
}
