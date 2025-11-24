package repository

import (
	"context"
	"go-payment-bridge/internal/model"
)

type PaymentRepository interface {
	// Inserts a new payment into the database
	Create(ctx context.Context, payment *model.Payment) error

	// Retrieves a payment by its idempotency key
	GetByIdempotencyKey(ctx context.Context, key string) (*model.Payment, error)

	// Updates the status of a payment
	UpdateStatus(ctx context.Context, idempotencyKey string, status model.PaymentStatus) error

	Close() error
}
