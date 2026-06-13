// Package errcode defines business-level sentinel errors used across the application.
// Handlers map these to appropriate HTTP status codes; services return them to indicate
// specific failure reasons without leaking implementation details.
package errcode

import "errors"

var (
	// ErrProductNotFound is returned when a product lookup by ID yields no result.
	ErrProductNotFound = errors.New("product not found")

	// ErrProductNotAvailable is returned when an order references an inactive (delisted) product.
	ErrProductNotAvailable = errors.New("product not available (inactive)")

	// ErrInsufficientStock is returned when a stock deduction would bring inventory below zero.
	ErrInsufficientStock = errors.New("insufficient stock")

	// ErrOrderNotFound is returned when an order lookup by ID yields no result.
	ErrOrderNotFound = errors.New("order not found")

	// ErrInvalidStatusTransition is returned when a status change violates the allowed transition map.
	ErrInvalidStatusTransition = errors.New("invalid status transition")

	// ErrInvalidTimeRange is returned when the start time is after the end time.
	ErrInvalidTimeRange = errors.New("invalid time range")
)
