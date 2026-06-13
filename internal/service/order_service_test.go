package service

import (
	"context"
	"sync"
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

// OrderServiceTestSuite tests order creation, status transitions, and concurrent safety.
// Uses SetMaxOpenConns(1) to ensure all goroutines share the same :memory: SQLite instance.
type OrderServiceTestSuite struct {
	suite.Suite
	db          *gorm.DB
	svc         *OrderService
	productRepo repository.ProductRepository
	logRepo     repository.InventoryLogRepository
}

func (s *OrderServiceTestSuite) SetupSuite() {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(s.T(), err)

	db.AutoMigrate(&model.Product{}, &model.Order{}, &model.OrderItem{}, &model.InventoryLog{})

	sqlDB, _ := db.DB()
	// Force single connection so all goroutines share the same :memory: database.
	sqlDB.SetMaxOpenConns(1)
	sqlDB.Exec("PRAGMA journal_mode=WAL;")
	sqlDB.Exec("PRAGMA busy_timeout=5000;")

	s.db = db
	s.productRepo = repository.NewProductRepository(db)
	s.logRepo = repository.NewInventoryLogRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	s.svc = NewOrderService(db, orderRepo, s.productRepo, s.logRepo)
}

func (s *OrderServiceTestSuite) TearDownSuite() {
	sqlDB, _ := s.db.DB()
	sqlDB.Close()
}

// SetupTest clears all tables before each test to ensure isolation.
func (s *OrderServiceTestSuite) SetupTest() {
	s.db.Exec("DELETE FROM order_items")
	s.db.Exec("DELETE FROM inventory_logs")
	s.db.Exec("DELETE FROM orders")
	s.db.Exec("DELETE FROM products")
}

// seedProduct creates a product with the given fields for test setup.
func (s *OrderServiceTestSuite) seedProduct(id uint, name string, price, stock int) {
	s.db.Create(&model.Product{
		ID: id, Name: name, Price: price, Stock: stock, Status: model.ProductStatusActive,
	})
}

func TestOrderServiceSuite(t *testing.T) {
	suite.Run(t, new(OrderServiceTestSuite))
}

// INV-4: Successful order creates order + items + inventory logs and deducts stock.
func (s *OrderServiceTestSuite) TestCreateOrder_Success_SingleProduct() {
	s.seedProduct(1, "Widget", 500, 10)
	ctx := context.Background()

	order, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 3}},
	})
	require.NoError(s.T(), err)
	assert.Equal(s.T(), model.OrderStatusPending, order.Status)
	assert.Equal(s.T(), 1500, order.TotalAmount)
	assert.Len(s.T(), order.Items, 1)
	assert.Equal(s.T(), 3, order.Items[0].Quantity)
	assert.Equal(s.T(), 500, order.Items[0].Price)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 7, product.Stock)

	var logCount int64
	s.db.Model(&model.InventoryLog{}).Where("product_id = ? AND order_id = ?", 1, order.ID).Count(&logCount)
	assert.Equal(s.T(), int64(1), logCount)
}

// INV-4: Multi-product order calculates correct total and creates all items.
func (s *OrderServiceTestSuite) TestCreateOrder_Success_MultiProduct() {
	s.seedProduct(1, "A", 100, 10)
	s.seedProduct(2, "B", 200, 10)
	ctx := context.Background()

	order, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 2}, {ProductID: 2, Quantity: 3}},
	})
	require.NoError(s.T(), err)
	assert.Equal(s.T(), 800, order.TotalAmount)
	assert.Len(s.T(), order.Items, 2)
}

// INV-3: Order fails when product does not exist; stock is not affected.
func (s *OrderServiceTestSuite) TestCreateOrder_Fail_ProductNotFound() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	_, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 999, Quantity: 1}},
	})
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotFound)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 10, product.Stock)
}

// INV-3/INV-6: Order fails when product is inactive (delisted).
func (s *OrderServiceTestSuite) TestCreateOrder_Fail_ProductInactive() {
	s.db.Create(&model.Product{ID: 1, Name: "Off", Price: 100, Stock: 10, Status: model.ProductStatusInactive})
	ctx := context.Background()

	_, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 1}},
	})
	assert.ErrorIs(s.T(), err, errcode.ErrProductNotAvailable)
}

// INV-3/INV-5: Order fails when stock is insufficient; no log entries are created.
func (s *OrderServiceTestSuite) TestCreateOrder_Fail_InsufficientStock() {
	s.seedProduct(1, "A", 100, 5)
	ctx := context.Background()

	_, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 10}},
	})
	assert.ErrorIs(s.T(), err, errcode.ErrInsufficientStock)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 5, product.Stock)

	var logCount int64
	s.db.Model(&model.InventoryLog{}).Count(&logCount)
	assert.Equal(s.T(), int64(0), logCount)
}

// INV-7: Duplicate product_ids in request items are merged by summing quantities.
func (s *OrderServiceTestSuite) TestCreateOrder_MergeDuplicateProductIDs() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	order, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 2}, {ProductID: 1, Quantity: 3}},
	})
	require.NoError(s.T(), err)
	assert.Len(s.T(), order.Items, 1)
	assert.Equal(s.T(), 5, order.Items[0].Quantity)
	assert.Equal(s.T(), 500, order.TotalAmount)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 5, product.Stock)
}

// INV-8: Cancelling a pending order restores stock and writes a rollback log.
func (s *OrderServiceTestSuite) TestCancelOrder_Pending_RestoresStock() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	order, _ := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 3}},
	})

	err := s.svc.UpdateOrderStatus(ctx, order.ID, model.OrderStatusCancelled)
	require.NoError(s.T(), err)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 10, product.Stock)

	var logCount int64
	s.db.Model(&model.InventoryLog{}).Where("product_id = ? AND type = ?", 1, "in").Count(&logCount)
	assert.Equal(s.T(), int64(1), logCount)
}

// INV-8: Cancelling a paid order also restores stock.
func (s *OrderServiceTestSuite) TestCancelOrder_Paid_RestoresStock() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	order, _ := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 3}},
	})
	s.svc.UpdateOrderStatus(ctx, order.ID, model.OrderStatusPaid)

	err := s.svc.UpdateOrderStatus(ctx, order.ID, model.OrderStatusCancelled)
	require.NoError(s.T(), err)

	var product model.Product
	s.db.First(&product, 1)
	assert.Equal(s.T(), 10, product.Stock)
}

// INV-10: Double cancel is rejected as an invalid transition.
func (s *OrderServiceTestSuite) TestCancelOrder_DoubleCancelRejected() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	order, _ := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 1}},
	})
	s.svc.UpdateOrderStatus(ctx, order.ID, model.OrderStatusCancelled)

	err := s.svc.UpdateOrderStatus(ctx, order.ID, model.OrderStatusCancelled)
	assert.ErrorIs(s.T(), err, errcode.ErrInvalidStatusTransition)
}

// INV-10: Terminal states (completed, cancelled) reject all further transitions.
func (s *OrderServiceTestSuite) TestTerminalState_TransitionsRejected() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	for _, terminal := range []string{model.OrderStatusCompleted, model.OrderStatusCancelled} {
		order, _ := s.svc.CreateOrder(ctx, model.CreateOrderReq{
			Items: []model.OrderItemReq{{ProductID: 1, Quantity: 1}},
		})
		s.db.Model(&model.Order{}).Where("id = ?", order.ID).Update("status", terminal)

		for _, next := range []string{model.OrderStatusPending, model.OrderStatusPaid, model.OrderStatusShipped} {
			err := s.svc.UpdateOrderStatus(ctx, order.ID, next)
			assert.ErrorIs(s.T(), err, errcode.ErrInvalidStatusTransition, "terminal=%s next=%s should fail", terminal, next)
		}
	}
}

// INV-10: Invalid transition pending→shipped is rejected.
func (s *OrderServiceTestSuite) TestInvalidTransition_PendingToShipped() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	order, _ := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 1}},
	})

	err := s.svc.UpdateOrderStatus(ctx, order.ID, model.OrderStatusShipped)
	assert.ErrorIs(s.T(), err, errcode.ErrInvalidStatusTransition)
}

// INV-12: Order amount uses price snapshot from DB at order time, not client-provided prices.
func (s *OrderServiceTestSuite) TestCreateOrder_PriceSnapshot() {
	s.seedProduct(1, "A", 500, 10)
	ctx := context.Background()

	order, _ := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 2}},
	})

	s.db.Model(&model.Product{}).Where("id = ?", 1).Update("price", 800)

	loaded, _ := s.svc.GetOrder(ctx, order.ID)
	assert.Equal(s.T(), 1000, loaded.TotalAmount)
	assert.Equal(s.T(), 500, loaded.Items[0].Price)
}

// INV-11: Concurrent orders cannot oversell — total purchased never exceeds initial stock.
func (s *OrderServiceTestSuite) TestConcurrentOrders_NoOversell() {
	s.seedProduct(1, "Hot Item", 100, 10)
	ctx := context.Background()

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		success  int
		failures int
	)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// Recover from any panic (e.g., sqlite busy) and count as failure.
			defer func() {
				if r := recover(); r != nil {
					mu.Lock()
					failures++
					mu.Unlock()
				}
			}()
			_, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
				Items: []model.OrderItemReq{{ProductID: 1, Quantity: 1}},
			})
			mu.Lock()
			if err != nil {
				failures++
			} else {
				success++
			}
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	var product model.Product
	s.db.First(&product, 1)
	assert.GreaterOrEqual(s.T(), product.Stock, 0)
	assert.LessOrEqual(s.T(), success, 10, "successful orders should not exceed stock")

	// INV-1 invariant: initial stock = final stock + total purchased
	var totalPurchased int64
	s.db.Raw("SELECT COALESCE(SUM(quantity), 0) FROM order_items WHERE product_id = ?", 1).Scan(&totalPurchased)
	assert.Equal(s.T(), int64(10), int64(product.Stock)+totalPurchased, "initial stock should equal final stock + purchased")
}

// INV-1: Stock can never go negative, even with a failed order attempt.
func (s *OrderServiceTestSuite) TestStock_NeverNegative() {
	s.seedProduct(1, "A", 100, 3)
	ctx := context.Background()

	_, err := s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 10}},
	})
	assert.Error(s.T(), err)

	var product model.Product
	s.db.First(&product, 1)
	assert.GreaterOrEqual(s.T(), product.Stock, 0)
}

// INV-2: Every stock change has a corresponding inventory log entry.
func (s *OrderServiceTestSuite) TestStockChanges_HaveLogs() {
	s.seedProduct(1, "A", 100, 10)
	ctx := context.Background()

	s.svc.CreateOrder(ctx, model.CreateOrderReq{
		Items: []model.OrderItemReq{{ProductID: 1, Quantity: 2}},
	})

	var product model.Product
	s.db.First(&product, 1)

	var logCount int64
	s.db.Model(&model.InventoryLog{}).Where("product_id = ?", 1).Count(&logCount)
	assert.Equal(s.T(), int64(1), logCount)
}
