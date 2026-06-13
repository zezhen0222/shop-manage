package model

import "time"

// Product status constants — uses strings instead of ints for readability.
// Delisting = set Status to inactive; no soft-delete (DeletedAt) is used.
const (
	ProductStatusActive   = "active"
	ProductStatusInactive = "inactive"
)

// Product represents a sellable item in the shop.
type Product struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"not null"`
	Description string    `json:"description"`
	Price       int       `json:"price" gorm:"not null"`          // price in cents (or smallest currency unit)
	Stock       int       `json:"stock" gorm:"not null;default:0"` // current available inventory
	Status      string    `json:"status" gorm:"not null;default:active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateProductReq is the request body for creating a new product.
type CreateProductReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Price       int    `json:"price" binding:"required,min=0"`
	Stock       int    `json:"stock" binding:"min=0"` // optional, defaults to 0
}

// UpdateProductReq allows partial updates — nil fields are left unchanged.
type UpdateProductReq struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Price       *int    `json:"price" binding:"omitempty,min=0"`
	Status      *string `json:"status" binding:"omitempty,oneof=active inactive"`
}

// ProductListResp wraps a paginated product list with total count.
type ProductListResp struct {
	Total    int64     `json:"total"`
	Products []Product `json:"products"`
}
