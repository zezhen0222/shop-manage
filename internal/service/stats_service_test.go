package service

import (
	"context"
	"testing"
	"time"

	"shop-manager/internal/model"
	"shop-manager/internal/repository"
	"shop-manager/pkg/errcode"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

type StatsServiceTestSuite struct {
	suite.Suite
	db  *gorm.DB
	svc *StatsService
}

func (s *StatsServiceTestSuite) SetupSuite() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(s.T(), err)

	db.AutoMigrate(&model.Product{}, &model.Order{}, &model.OrderItem{}, &model.InventoryLog{})

	sqlDB, _ := db.DB()
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	sqlDB.Exec("PRAGMA busy_timeout=5000;")

	s.db = db
	repo := repository.NewStatsRepository(db)
	s.svc = NewStatsService(repo)
}

func (s *StatsServiceTestSuite) TearDownSuite() {
	sqlDB, _ := s.db.DB()
	sqlDB.Close()
}

func (s *StatsServiceTestSuite) SetupTest() {
	s.db.Exec("DELETE FROM order_items")
	s.db.Exec("DELETE FROM inventory_logs")
	s.db.Exec("DELETE FROM orders")
	s.db.Exec("DELETE FROM products")
}

func TestStatsServiceSuite(t *testing.T) {
	suite.Run(t, new(StatsServiceTestSuite))
}

func (s *StatsServiceTestSuite) TestGetRevenue_ExcludePendingAndCancelled() {
	ctx := context.Background()

	s.db.Create(&model.Order{Status: model.OrderStatusPaid, TotalAmount: 1000})
	s.db.Create(&model.Order{Status: model.OrderStatusShipped, TotalAmount: 2000})
	s.db.Create(&model.Order{Status: model.OrderStatusPending, TotalAmount: 500})
	s.db.Create(&model.Order{Status: model.OrderStatusCancelled, TotalAmount: 300})

	revenue, err := s.svc.GetRevenue(ctx, model.Order{}.CreatedAt, model.Order{}.CreatedAt)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(3000), revenue)
}

func (s *StatsServiceTestSuite) TestGetRevenue_NoOrders() {
	ctx := context.Background()
	revenue, err := s.svc.GetRevenue(ctx, model.Order{}.CreatedAt, model.Order{}.CreatedAt)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(0), revenue)
}

func (s *StatsServiceTestSuite) TestGetRevenue_InvalidTimeRange() {
	ctx := context.Background()
	start := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC) // before start

	_, err := s.svc.GetRevenue(ctx, start, end)
	assert.ErrorIs(s.T(), err, errcode.ErrInvalidTimeRange)
}

func (s *StatsServiceTestSuite) TestGetTopProducts() {
	o1 := model.Order{Status: model.OrderStatusCompleted}
	s.db.Create(&o1)
	s.db.Create(&model.OrderItem{OrderID: o1.ID, ProductID: 1, ProductName: "Best", Quantity: 10})
	s.db.Create(&model.OrderItem{OrderID: o1.ID, ProductID: 2, ProductName: "Ok", Quantity: 5})

	o2 := model.Order{Status: model.OrderStatusCancelled}
	s.db.Create(&o2)
	s.db.Create(&model.OrderItem{OrderID: o2.ID, ProductID: 1, ProductName: "Best", Quantity: 3})

	ctx := context.Background()
	results, err := s.svc.GetTopProducts(ctx, 10)
	require.NoError(s.T(), err)
	if assert.Len(s.T(), results, 2) {
		assert.Equal(s.T(), "Best", results[0].Name)
		assert.Equal(s.T(), 10, results[0].TotalSold)
		assert.Equal(s.T(), "Ok", results[1].Name)
		assert.Equal(s.T(), 5, results[1].TotalSold)
	}
}

func (s *StatsServiceTestSuite) TestGetLowStockProducts() {
	s.db.Create(&model.Product{Name: "Low", Stock: 3, Status: model.ProductStatusActive, Price: 100})
	s.db.Create(&model.Product{Name: "High", Stock: 10, Status: model.ProductStatusActive, Price: 100})
	s.db.Create(&model.Product{Name: "Off", Stock: 1, Status: model.ProductStatusInactive, Price: 100})

	ctx := context.Background()
	products, err := s.svc.GetLowStockProducts(ctx, 5)
	require.NoError(s.T(), err)
	if assert.Len(s.T(), products, 1) {
		assert.Equal(s.T(), "Low", products[0].Name)
	}
}
