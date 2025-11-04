package repository

import (
	"context"
	"database/sql"
	"fmt"
	"mambu-payments/internal/model"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// sqlitePaymentRepository implements PaymentRepository for SQLite
// Following Single Responsibility - only database operations
type sqlitePaymentRepository struct {
	db *sql.DB
}

// NewSQLitePaymentRepository creates a new SQLite payment repository
// Following Dependency Inversion - returns interface
func NewSQLitePaymentRepository(dbPath string) (PaymentRepository, error) {
	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &sqlitePaymentRepository{db: db}

	// Initialize schema
	if err := repo.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return repo, nil
}

// initSchema creates the payments table if it doesn't exist
func (r *sqlitePaymentRepository) initSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS payments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		debtor_iban TEXT NOT NULL,
		debtor_name TEXT NOT NULL,
		creditor_iban TEXT NOT NULL,
		creditor_name TEXT NOT NULL,
		amount REAL NOT NULL,
		idempotency_unique_key TEXT NOT NULL UNIQUE,
		status TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_idempotency_key ON payments(idempotency_unique_key);
	CREATE INDEX IF NOT EXISTS idx_status ON payments(status);
	`

	_, err := r.db.Exec(query)
	return err
}

// Create inserts a new payment into the database
func (r *sqlitePaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	query := `
		INSERT INTO payments (
			debtor_iban, debtor_name, creditor_iban, creditor_name, 
			amount, idempotency_unique_key, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	payment.CreatedAt = now
	payment.UpdatedAt = now
	payment.Status = model.PaymentStatusPending

	result, err := r.db.ExecContext(
		ctx,
		query,
		payment.DebtorIBAN,
		payment.DebtorName,
		payment.CreditorIBAN,
		payment.CreditorName,
		payment.Amount,
		payment.IdempotencyUniqueKey,
		payment.Status,
		payment.CreatedAt,
		payment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert payment: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	payment.ID = id
	return nil
}

// GetByIdempotencyKey retrieves a payment by its idempotency key
func (r *sqlitePaymentRepository) GetByIdempotencyKey(ctx context.Context, key string) (*model.Payment, error) {
	query := `
		SELECT id, debtor_iban, debtor_name, creditor_iban, creditor_name,
			   amount, idempotency_unique_key, status, created_at, updated_at
		FROM payments
		WHERE idempotency_unique_key = ?
	`

	payment := &model.Payment{}
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&payment.ID,
		&payment.DebtorIBAN,
		&payment.DebtorName,
		&payment.CreditorIBAN,
		&payment.CreditorName,
		&payment.Amount,
		&payment.IdempotencyUniqueKey,
		&payment.Status,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	return payment, nil
}

// UpdateStatus updates the status of a payment
func (r *sqlitePaymentRepository) UpdateStatus(ctx context.Context, idempotencyKey string, status model.PaymentStatus) error {
	query := `
		UPDATE payments
		SET status = ?, updated_at = ?
		WHERE idempotency_unique_key = ?
	`

	result, err := r.db.ExecContext(ctx, query, status, time.Now(), idempotencyKey)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("payment with idempotency key %s not found", idempotencyKey)
	}

	return nil
}

// Close closes the database connection
func (r *sqlitePaymentRepository) Close() error {
	return r.db.Close()
}
