package service

import (
	"context"
	"errors"
	"time"

	"shop-manager/internal/model"
	"shop-manager/internal/repository"
	"shop-manager/pkg/errcode"

	"gorm.io/gorm"
)

// validTransitions defines the allowed order status state machine.
// Keys are current states; values are the states they can transition to.
// States not present as keys (completed, cancelled) are terminal.
var validTransitions = map[string][]string{
	model.OrderStatusPending: {model.OrderStatusPaid, model.OrderStatusCancelled},
	model.OrderStatusPaid:    {model.OrderStatusShipped, model.OrderStatusCancelled},
	model.OrderStatusShipped: {model.OrderStatusCompleted},
}

// OrderService handles order creation, status transitions, and queries.
// Order creation is transactional: validate → deduct stock → create order → create items → write audit logs.
type OrderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
	logRepo     repository.InventoryLogRepository
	db          *gorm.DB
}

func NewOrderService(db *gorm.DB, orderRepo repository.OrderRepository, productRepo repository.ProductRepository, logRepo repository.InventoryLogRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		logRepo:     logRepo,
		db:          db,
	}
}

// CreateOrder implements the core order flow (INV-1 through INV-12):
//  1. Merge duplicate ProductIDs by summing quantities (INV-7)
//  2. Validate all products exist, are active, and have sufficient stock (INV-3, INV-5, INV-6)
//  3. Snapshot prices from DB at order time (INV-12)
//  4. Execute atomically: DeductStock → Create order → CreateItems → CreateBatch logs (INV-4)
func (s *OrderService) CreateOrder(ctx context.Context, req model.CreateOrderReq) (*model.Order, error) {
	merged := mergeItems(req.Items)

	productPrices := make(map[uint]model.Product)
	deductions := make(map[uint]int)

	// Pre-validate: check product existence, status, and stock before entering transaction.
	for productID, qty := range merged {
		product, err := s.productRepo.GetByID(ctx, productID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errcode.ErrProductNotFound
			}
			return nil, err
		}
		if product.Status != model.ProductStatusActive {
			return nil, errcode.ErrProductNotAvailable
		}
		if product.Stock < qty {
			return nil, errcode.ErrInsufficientStock
		}
		productPrices[productID] = *product
		deductions[productID] = qty
	}

	// Prepare order items and audit logs with price snapshots.
	var order model.Order
	var orderItems []model.OrderItem
	var logs []model.InventoryLog
	var totalAmount int

	for productID, qty := range merged {
		p := productPrices[productID]
		orderItems = append(orderItems, model.OrderItem{
			ProductID:   productID,
			ProductName: p.Name,
			Quantity:    qty,
			Price:       p.Price, // price snapshot (INV-12)
		})
		totalAmount += p.Price * qty
		logs = append(logs, model.InventoryLog{
			ProductID: productID,
			Type:      "out",
			Quantity:  qty,
			Note:      "order deduction",
		})
	}

	order = model.Order{
		Status:      model.OrderStatusPending,
		TotalAmount: totalAmount,
		Remark:      req.Remark,
	}

	// Atomic transaction: all-or-nothing — if DeductStock fails, nothing is written.
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.productRepo.DeductStock(ctx, tx, deductions); err != nil {
			return err
		}
		if err := s.orderRepo.Create(ctx, tx, &order); err != nil {
			return err
		}
		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := s.orderRepo.CreateItems(ctx, tx, orderItems); err != nil {
			return err
		}
		for i := range logs {
			logs[i].OrderID = &order.ID
		}
		if err := s.logRepo.CreateBatch(ctx, tx, logs); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Reload the order with preloaded items for the response.
	created, err := s.orderRepo.GetByID(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	return created, nil
}

// UpdateOrderStatus transitions an order to a new status per the validTransitions map.
// Cancelling restores stock and writes rollback audit logs (INV-8).
// Terminal states (completed, cancelled) cannot be transitioned (INV-10).
func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID uint, newStatus string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errcode.ErrOrderNotFound
		}
		return err
	}

	// Check if current status has any allowed transitions.
	allowed, ok := validTransitions[order.Status]
	if !ok {
		return errcode.ErrInvalidStatusTransition
	}
	found := false
	for _, s := range allowed {
		if s == newStatus {
			found = true
			break
		}
	}
	if !found {
		return errcode.ErrInvalidStatusTransition
	}

	// Cancellation path: restore stock and write rollback logs.
	if newStatus == model.OrderStatusCancelled {
		restores := make(map[uint]int)
		for _, item := range order.Items {
			restores[item.ProductID] += item.Quantity
		}
		var logs []model.InventoryLog
		err := s.db.Transaction(func(tx *gorm.DB) error {
			if err := s.orderRepo.UpdateStatus(ctx, tx, orderID, newStatus); err != nil {
				return err
			}
			if err := s.productRepo.RestoreStock(ctx, tx, restores); err != nil {
				return err
			}
			for pid, qty := range restores {
				logs = append(logs, model.InventoryLog{
					ProductID: pid,
					Type:      "in",
					Quantity:  qty,
					Note:      "order cancellation rollback",
					OrderID:   &orderID,
				})
			}
			if err := s.logRepo.CreateBatch(ctx, tx, logs); err != nil {
				return err
			}
			return nil
		})
		return err
	}

	// Non-cancellation path: simple status update in a transaction.
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.orderRepo.UpdateStatus(ctx, tx, orderID, newStatus)
	})
}

// GetOrder returns a single order with preloaded items.
func (s *OrderService) GetOrder(ctx context.Context, orderID uint) (*model.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errcode.ErrOrderNotFound
		}
		return nil, err
	}
	return order, nil
}

// ListOrders returns a paginated, optionally filtered order list.
func (s *OrderService) ListOrders(ctx context.Context, page, pageSize int, status string, startTime, endTime time.Time) ([]model.Order, int64, error) {
	return s.orderRepo.List(ctx, page, pageSize, status, startTime, endTime)
}

// mergeItems aggregates duplicate ProductIDs by summing their quantities (INV-7).
func mergeItems(items []model.OrderItemReq) map[uint]int {
	merged := make(map[uint]int)
	for _, item := range items {
		merged[item.ProductID] += item.Quantity
	}
	return merged
}
