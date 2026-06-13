package model

import "time"

// InventoryLog records every stock change for audit purposes (INV-2).
// Type is either "in" (restock/cancellation rollback) or "out" (order deduction).
// OrderID is nullable: set for order-related changes, nil for manual stock operations.
type InventoryLog struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID uint      `json:"product_id" gorm:"not null;index"`
	Type      string    `json:"type" gorm:"not null"`  // "in" or "out"
	Quantity  int       `json:"quantity" gorm:"not null"`
	Note      string    `json:"note"`                    // human-readable reason
	OrderID   *uint     `json:"order_id" gorm:"index"`   // nil for manual operations, set for order-related
	CreatedAt time.Time `json:"created_at"`
}

// StockOperationReq is the request body for manual stock-in / stock-out operations.
type StockOperationReq struct {
	Quantity int    `json:"quantity" binding:"required,min=1"`
	Note     string `json:"note"`
}
