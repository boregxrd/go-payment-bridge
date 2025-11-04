package repository

const (
	createTableSQL = `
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

	selectPaymentFields = `
		id, debtor_iban, debtor_name, creditor_iban, creditor_name,
		amount, idempotency_unique_key, status, created_at, updated_at
	`

	queryCreate = `
		INSERT INTO payments (
			debtor_iban, debtor_name, creditor_iban, creditor_name, 
			amount, idempotency_unique_key, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	queryUpdateStatus = `
		UPDATE payments SET status = ?, updated_at = ? WHERE idempotency_unique_key = ?
	`
)
