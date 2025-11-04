package payment

import (
	"context"
	"mambu-payments/internal/model"
)

// PaymentService defines the interface for payment business logic
// Following Single Responsibility Principle - handles payment processing orchestration
type PaymentService interface {
	// ProcessPayment validates, stores, and generates XML for a payment request
	ProcessPayment(ctx context.Context, req *model.PaymentRequest) (*model.Payment, error)

	// UpdatePaymentStatus updates the status of a payment by idempotency key
	UpdatePaymentStatus(ctx context.Context, idempotencyKey string, status model.PaymentStatus) error
}

type XMLGenerator interface {
	GeneratePaymentXML(payment *model.Payment) error
}

type PaymentValidator interface {
	Validate(req *model.PaymentRequest) error
}
