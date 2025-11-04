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

// XMLGenerator defines the interface for XML generation
// Following Interface Segregation Principle - separate concern
type XMLGenerator interface {
	// GeneratePaymentXML creates an XML file for the payment
	GeneratePaymentXML(payment *model.Payment) error
}

// PaymentValidator defines the interface for payment validation
// Following Single Responsibility Principle
type PaymentValidator interface {
	// Validate validates a payment request against the JSON schema
	Validate(req *model.PaymentRequest) error
}
