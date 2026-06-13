package model

import "time"

// Order status constants.
// Valid transitions: pending→paid/cancelled, paid→shipped/cancelled, shipped→completed.
// Completed and cancelled are terminal states (no further transitions allowed).
const (
	OrderStatusPending   = "pending"
	OrderStatusPaid      = "paid"
	OrderStatusShipped   = "shipped"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)

// Order represents a customer order with aggregated total and line items.
type Order struct {
	ID          uint        `json:"id" gorm:"primaryKey;autoIncrement"`
	Status      string      `json:"status" gorm:"not null;default:pending"`
	TotalAmount int         `json:"total_amount" gorm:"not null"` // sum of (item.Price * item.Quantity) at order time
	Remark      string      `json:"remark"`
	Items       []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// OrderItem is a single line item within an order.
// Price is snapshotted from the product at order-creation time (INV-12).
type OrderItem struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderID     uint      `json:"order_id" gorm:"not null;index"`
	ProductID   uint      `json:"product_id" gorm:"not null"`
	ProductName string    `json:"product_name" gorm:"not null"` // denormalized for historical records
	Quantity    int       `json:"quantity" gorm:"not null"`
	Price       int       `json:"price" gorm:"not null"`        // price snapshot at order time (INV-12)
	CreatedAt   time.Time `json:"created_at"`
}

// OrderItemReq is a single item in a create-order request.
type OrderItemReq struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

// CreateOrderReq is the request body for placing a new order.
// Duplicate ProductIDs in Items are merged by summing quantities (INV-7).
type CreateOrderReq struct {
	Items  []OrderItemReq `json:"items" binding:"required,min=1,dive"`
	Remark string         `json:"remark"`
}

// UpdateOrderStatusReq is the request body for changing order status.
type UpdateOrderStatusReq struct {
	Status string `json:"status" binding:"required,oneof=paid shipped completed cancelled"`
}

// OrderListReq holds optional query parameters for listing orders.
type OrderListReq struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"page_size"`
	Status    string `form:"status"`
	StartTime string `form:"start_time"` // RFC3339 format
	EndTime   string `form:"end_time"`   // RFC3339 format
}

// OrderDetailResp wraps a single order with its items.
type OrderDetailResp struct {
	Order Order `json:"order"`
}

// OrderListResp wraps a paginated order list with total count.
type OrderListResp struct {
	Total  int64   `json:"total"`
	Orders []Order `json:"orders"`
}
