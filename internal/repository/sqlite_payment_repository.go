package repository

import (
	"context"
	"database/sql"
	"fmt"
	"mambu-payments/internal/model"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type sqlitePaymentRepository struct {
	db *sql.DB
}

func NewSQLitePaymentRepository(dbPath string) (PaymentRepository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to init and open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &sqlitePaymentRepository{db: db}

	if err := repo.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return repo, nil
}

func (r *sqlitePaymentRepository) initSchema() error {
	_, err := r.db.Exec(createTableSQL)
	return err
}

func (r *sqlitePaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	now := time.Now()
	payment.CreatedAt = now
	payment.UpdatedAt = now
	payment.Status = model.PaymentStatusPending

	result, err := r.db.ExecContext(
		ctx,
		queryCreate,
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

func (r *sqlitePaymentRepository) GetByIdempotencyKey(ctx context.Context, key string) (*model.Payment, error) {
	query := fmt.Sprintf("SELECT %s FROM payments WHERE idempotency_unique_key = ?", selectPaymentFields)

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

func (r *sqlitePaymentRepository) UpdateStatus(ctx context.Context, idempotencyKey string, status model.PaymentStatus) error {
	result, err := r.db.ExecContext(ctx, queryUpdateStatus, status, time.Now(), idempotencyKey)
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

func (r *sqlitePaymentRepository) Close() error {
	return r.db.Close()
}
