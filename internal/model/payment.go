package model

import "time"

// PaymentStatus represents the status of a payment
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusProcessed PaymentStatus = "PROCESSED"
	PaymentStatusRejected  PaymentStatus = "REJECTED"
)

// Payment represents a payment entity
type Payment struct {
	ID                   int64         `json:"id" db:"id"`
	DebtorIBAN           string        `json:"debtor_iban" db:"debtor_iban"`
	DebtorName           string        `json:"debtor_name" db:"debtor_name"`
	CreditorIBAN         string        `json:"creditor_iban" db:"creditor_iban"`
	CreditorName         string        `json:"creditor_name" db:"creditor_name"`
	Amount               float64       `json:"ammount" db:"amount"` // Note: keeping "ammount" typo in JSON for compatibility with schema
	IdempotencyUniqueKey string        `json:"idempotency_unique_key" db:"idempotency_unique_key"`
	Status               PaymentStatus `json:"status" db:"status"`
	CreatedAt            time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at" db:"updated_at"`
}

// PaymentRequest represents the incoming payment request
type PaymentRequest struct {
	DebtorIBAN           string  `json:"debtor_iban"`
	DebtorName           string  `json:"debtor_name"`
	CreditorIBAN         string  `json:"creditor_iban"`
	CreditorName         string  `json:"creditor_name"`
	Amount               float64 `json:"ammount"` // Note: keeping typo from schema
	IdempotencyUniqueKey string  `json:"idempotency_unique_key"`
}

// BankResponse represents the response from the bank
type BankResponse struct {
	ID     string        `csv:"ID"`
	Status PaymentStatus `csv:"STATUS"`
}
