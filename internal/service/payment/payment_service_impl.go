package payment

import (
	"context"
	"fmt"
	"mambu-payments/internal/model"
	"mambu-payments/internal/repository"
)

// paymentService implements PaymentService interface
// Following Single Responsibility - orchestrates payment processing
type paymentService struct {
	repo      repository.PaymentRepository
	validator PaymentValidator
	xmlGen    XMLGenerator
}

// NewPaymentService creates a new payment service
// Following Dependency Inversion - depends on interfaces
func NewPaymentService(
	repo repository.PaymentRepository,
	validator PaymentValidator,
	xmlGen XMLGenerator,
) PaymentService {
	return &paymentService{
		repo:      repo,
		validator: validator,
		xmlGen:    xmlGen,
	}
}

// ProcessPayment validates, stores, and generates XML for a payment request
// Following Single Responsibility - orchestration logic only
func (s *paymentService) ProcessPayment(ctx context.Context, req *model.PaymentRequest) (*model.Payment, error) {
	// Step 1: Validate request against JSON schema
	if err := s.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Step 2: Check for duplicate idempotency key
	existing, err := s.repo.GetByIdempotencyKey(ctx, req.IdempotencyUniqueKey)
	if err != nil {
		return nil, fmt.Errorf("failed to check idempotency: %w", err)
	}
	if existing != nil {
		// Idempotent: return existing payment
		return existing, nil
	}

	// Step 3: Create payment entity
	payment := &model.Payment{
		DebtorIBAN:           req.DebtorIBAN,
		DebtorName:           req.DebtorName,
		CreditorIBAN:         req.CreditorIBAN,
		CreditorName:         req.CreditorName,
		Amount:               req.Amount,
		IdempotencyUniqueKey: req.IdempotencyUniqueKey,
	}

	// Step 4: Store in database
	if err := s.repo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to store payment: %w", err)
	}

	// Step 5: Generate XML file for bank
	if err := s.xmlGen.GeneratePaymentXML(payment); err != nil {
		return nil, fmt.Errorf("failed to generate XML: %w", err)
	}

	return payment, nil
}

// UpdatePaymentStatus updates the status of a payment
func (s *paymentService) UpdatePaymentStatus(ctx context.Context, idempotencyKey string, status model.PaymentStatus) error {
	return s.repo.UpdateStatus(ctx, idempotencyKey, status)
}
