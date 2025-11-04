package repository

import (
	"context"
	"mambu-payments/internal/model"
)

// PaymentRepository defines the interface for payment data access
// Following Interface Segregation Principle - only methods needed for payment operations
type PaymentRepository interface {
	// Create inserts a new payment into the database
	Create(ctx context.Context, payment *model.Payment) error

	// GetByIdempotencyKey retrieves a payment by its idempotency key
	GetByIdempotencyKey(ctx context.Context, key string) (*model.Payment, error)

	// UpdateStatus updates the status of a payment
	UpdateStatus(ctx context.Context, idempotencyKey string, status model.PaymentStatus) error

	// Close closes the database connection
	Close() error
}
