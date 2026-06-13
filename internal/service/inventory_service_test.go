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

// InventoryServiceTestSuite groups all inventory service tests with a shared :memory: SQLite DB.
type InventoryServiceTestSuite struct {
	suite.Suite
	db       *gorm.DB
	svc      *InventoryService
	logRepo  repository.InventoryLogRepository
}

func (s *InventoryServiceTestSuite) SetupSuite() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(s.T(), err)

	db.AutoMigrate(&model.Product{}, &model.InventoryLog{})

	sqlDB, _ := db.DB()
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	sqlDB.Exec("PRAGMA busy_timeout=5000;")

	s.db = db
	productRepo := repository.NewProductRepository(db)
	s.logRepo = repository.NewInventoryLogRepository(db)
	s.svc = NewInventoryService(db, productRepo, s.logRepo)
}

func (s *InventoryServiceTestSuite) TearDownSuite() {
	sqlDB, _ := s.db.DB()
	sqlDB.Close()
}

// SetupTest clears all tables and seeds a default product before each test.
func (s *InventoryServiceTestSuite) SetupTest() {
	s.db.Exec("DELETE FROM inventory_logs")
	s.db.Exec("DELETE FROM products")
	s.db.Create(&model.Product{ID: 1, Name: "Test", Price: 100, Stock: 10, Status: model.ProductStatusActive})
}

func TestInventoryServiceSuite(t *testing.T) {
	suite.Run(t, new(InventoryServiceTestSuite))
}

// INV-2: Stock-in increases stock and creates an "in" audit log.
func (s *InventoryServiceTestSuite) TestStockIn_Success() {
	ctx := context.Background()
	err := s.svc.StockIn(ctx, 1, 10, "restock")
	require.NoError(s.T(), err)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 20, product.Stock)

	var logs []model.InventoryLog
	s.db.Where("product_id = ?", 1).Find(&logs)
	assert.Equal(s.T(), 1, len(logs))
	assert.Equal(s.T(), "in", logs[0].Type)
	assert.Equal(s.T(), 10, logs[0].Quantity)
	assert.Equal(s.T(), "restock", logs[0].Note)
}

// INV-2: Stock-out decreases stock and creates an "out" audit log.
func (s *InventoryServiceTestSuite) TestStockOut_Success() {
	ctx := context.Background()
	err := s.svc.StockOut(ctx, 1, 5, "sold")
	require.NoError(s.T(), err)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 5, product.Stock)

	var logs []model.InventoryLog
	s.db.Where("product_id = ?", 1).Find(&logs)
	assert.Equal(s.T(), 1, len(logs))
	assert.Equal(s.T(), "out", logs[0].Type)
	assert.Equal(s.T(), 5, logs[0].Quantity)
}

// INV-1: Stock-out with insufficient stock is rejected and no log is created.
func (s *InventoryServiceTestSuite) TestStockOut_InsufficientStock() {
	ctx := context.Background()
	err := s.svc.StockOut(ctx, 1, 100, "too many")
	assert.ErrorIs(s.T(), err, errcode.ErrInsufficientStock)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 10, product.Stock)

	var logCount int64
	s.db.Model(&model.InventoryLog{}).Where("product_id = ?", 1).Count(&logCount)
	assert.Equal(s.T(), int64(0), logCount)
}

func (s *InventoryServiceTestSuite) TestStockOut_NonExistentProduct() {
	ctx := context.Background()
	err := s.svc.StockOut(ctx, 99999, 1, "nope")
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotFound)
}

func (s *InventoryServiceTestSuite) TestStockIn_NonExistentProduct() {
	ctx := context.Background()
	err := s.svc.StockIn(ctx, 99999, 1, "nope")
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotFound)
}

// INV-2: Logs are returned newest-first with deterministic ordering (created_at DESC, id DESC tiebreaker).
func (s *InventoryServiceTestSuite) TestGetProductLogs() {
	ctx := context.Background()
	s.svc.StockIn(ctx, 1, 5, "in1")
	s.svc.StockOut(ctx, 1, 2, "out1")

	logs, total, err := s.svc.GetProductLogs(ctx, 1, 1, 10)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(2), total)
	assert.Len(s.T(), logs, 2)
	assert.Equal(s.T(), "out1", logs[0].Note)
	assert.Equal(s.T(), "in1", logs[1].Note)
}
