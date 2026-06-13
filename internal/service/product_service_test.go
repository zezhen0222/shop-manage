package service

import (
	"context"
	"testing"

	"shop-manager/internal/model"
	"shop-manager/internal/repository"
	"shop-manager/pkg/errcode"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

type ProductServiceTestSuite struct {
	suite.Suite
	db   *gorm.DB
	svc  *ProductService
	repo repository.ProductRepository
}

func (s *ProductServiceTestSuite) SetupSuite() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(s.T(), err)

	db.AutoMigrate(&model.Product{})

	sqlDB, _ := db.DB()
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	sqlDB.Exec("PRAGMA busy_timeout=5000;")

	s.db = db
	s.repo = repository.NewProductRepository(db)
	s.svc = NewProductService(s.repo)
}

func (s *ProductServiceTestSuite) TearDownSuite() {
	sqlDB, _ := s.db.DB()
	sqlDB.Close()
}

func (s *ProductServiceTestSuite) SetupTest() {
	s.db.Session(&gorm.Session{NewDB: true}).Exec("DELETE FROM products")
}

func TestProductServiceSuite(t *testing.T) {
	suite.Run(t, new(ProductServiceTestSuite))
}

func (s *ProductServiceTestSuite) TestCreateProduct_Success() {
	ctx := context.Background()
	product, err := s.svc.CreateProduct(ctx, model.CreateProductReq{
		Name:  "Test Product",
		Price: 1000,
		Stock: 50,
	})
	require.NoError(s.T(), err)
	assert.Equal(s.T(), "Test Product", product.Name)
	assert.Equal(s.T(), 1000, product.Price)
	assert.Equal(s.T(), 50, product.Stock)
	assert.Equal(s.T(), model.ProductStatusActive, product.Status)
	assert.NotZero(s.T(), product.ID)
}

func (s *ProductServiceTestSuite) TestCreateProduct_Minimal() {
	ctx := context.Background()
	product, err := s.svc.CreateProduct(ctx, model.CreateProductReq{
		Name:  "Minimal",
		Price: 500,
	})
	require.NoError(s.T(), err)
	assert.Equal(s.T(), 0, product.Stock)
	assert.Equal(s.T(), model.ProductStatusActive, product.Status)
}

func (s *ProductServiceTestSuite) TestGetProduct_Exists() {
	ctx := context.Background()
	created, _ := s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "Find Me", Price: 200})

	product, err := s.svc.GetProduct(ctx, created.ID)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), "Find Me", product.Name)
}

func (s *ProductServiceTestSuite) TestGetProduct_NotFound() {
	ctx := context.Background()
	_, err := s.svc.GetProduct(ctx, 99999)
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotFound)
}

func (s *ProductServiceTestSuite) TestUpdateProduct_Success() {
	ctx := context.Background()
	created, _ := s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "Before", Price: 100})

	newName := "After"
	newPrice := 200
	product, err := s.svc.UpdateProduct(ctx, created.ID, model.UpdateProductReq{
		Name:  &newName,
		Price: &newPrice,
	})
	require.NoError(s.T(), err)
	assert.Equal(s.T(), "After", product.Name)
	assert.Equal(s.T(), 200, product.Price)
}

func (s *ProductServiceTestSuite) TestUpdateProduct_NotFound() {
	ctx := context.Background()
	name := "X"
	_, err := s.svc.UpdateProduct(ctx, 99999, model.UpdateProductReq{Name: &name})
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotFound)
}

func (s *ProductServiceTestSuite) TestDeleteProduct_SetsInactive() {
	ctx := context.Background()
	created, _ := s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "To Delete", Price: 100})

	err := s.svc.DeleteProduct(ctx, created.ID)
	require.NoError(s.T(), err)

	product, _ := s.svc.GetProduct(ctx, created.ID)
	assert.Equal(s.T(), model.ProductStatusInactive, product.Status)
}

func (s *ProductServiceTestSuite) TestDeleteProduct_NotFound() {
	ctx := context.Background()
	err := s.svc.DeleteProduct(ctx, 99999)
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotFound)
}

func (s *ProductServiceTestSuite) TestListProducts_Default() {
	ctx := context.Background()
	s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "P1", Price: 100})
	s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "P2", Price: 200})

	products, total, err := s.svc.ListProducts(ctx, 1, 10, nil)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(2), total)
	assert.Len(s.T(), products, 2)
}

func (s *ProductServiceTestSuite) TestListProducts_FilterByStatus() {
	ctx := context.Background()
	s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "Active", Price: 100})
	p, _ := s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "ToHide", Price: 200})
	s.db.Model(&model.Product{}).Where("id = ?", p.ID).Update("status", model.ProductStatusInactive)

	active := model.ProductStatusActive
	products, total, err := s.svc.ListProducts(ctx, 1, 10, &active)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(1), total)
	assert.Len(s.T(), products, 1)
	assert.Equal(s.T(), "Active", products[0].Name)
}

func (s *ProductServiceTestSuite) TestListProducts_Pagination() {
	ctx := context.Background()
	for i := 0; i < 15; i++ {
		s.svc.CreateProduct(ctx, model.CreateProductReq{Name: "Item", Price: 100})
	}

	products, total, err := s.svc.ListProducts(ctx, 1, 10, nil)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(15), total)
	assert.Len(s.T(), products, 10)

	products2, _, _ := s.svc.ListProducts(ctx, 2, 10, nil)
	assert.Len(s.T(), products2, 5)
}
