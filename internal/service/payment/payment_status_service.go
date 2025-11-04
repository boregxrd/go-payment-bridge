package payment

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"mambu-payments/internal/model"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// BankResponseWatcher watches for bank response files and updates payment status
// Following Single Responsibility - file watching and parsing
type BankResponseWatcher struct {
	bankFolder     string
	paymentService PaymentService
	watcher        *fsnotify.Watcher
}

// NewBankResponseWatcher creates a new bank response watcher
// Following Dependency Inversion - depends on service interface
func NewBankResponseWatcher(bankFolder string, paymentService PaymentService) (*BankResponseWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create watcher: %w", err)
	}

	return &BankResponseWatcher{
		bankFolder:     bankFolder,
		paymentService: paymentService,
		watcher:        watcher,
	}, nil
}

// Start begins watching the bank folder for response files
func (w *BankResponseWatcher) Start(ctx context.Context) error {
	// Ensure bank folder exists
	if err := os.MkdirAll(w.bankFolder, 0755); err != nil {
		return fmt.Errorf("failed to create bank folder: %w", err)
	}

	// Add bank folder to watcher
	if err := w.watcher.Add(w.bankFolder); err != nil {
		return fmt.Errorf("failed to watch bank folder: %w", err)
	}

	log.Printf("Started watching bank folder: %s", w.bankFolder)

	go w.watchLoop(ctx)

	return nil
}

// watchLoop processes file system events
func (w *BankResponseWatcher) watchLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping bank response watcher")
			return

		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			// Only process CREATE and WRITE events for CSV files
			if (event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Write == fsnotify.Write) &&
				strings.HasSuffix(strings.ToLower(event.Name), ".csv") {

				log.Printf("Detected bank response file: %s", event.Name)

				// Small delay to ensure file is fully written
				time.Sleep(100 * time.Millisecond)

				if err := w.processBankResponse(ctx, event.Name); err != nil {
					log.Printf("Error processing bank response: %v", err)
				}
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)
		}
	}
}

// processBankResponse parses a bank response CSV and updates payment status
func (w *BankResponseWatcher) processBankResponse(ctx context.Context, filePath string) error {
	// Open and parse CSV file
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	// Read all records
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return fmt.Errorf("invalid CSV: no data rows")
	}

	// Skip header and process data rows
	for i := 1; i < len(records); i++ {
		record := records[i]
		if len(record) < 2 {
			log.Printf("Skipping invalid record: %v", record)
			continue
		}

		idempotencyKey := strings.TrimSpace(record[0])
		statusStr := strings.TrimSpace(record[1])

		// Map status string to PaymentStatus
		var status model.PaymentStatus
		switch strings.ToUpper(statusStr) {
		case "PROCESSED":
			status = model.PaymentStatusProcessed
		case "REJECTED":
			status = model.PaymentStatusRejected
		default:
			log.Printf("Unknown status '%s' for payment %s", statusStr, idempotencyKey)
			continue
		}

		// Update payment status
		if err := w.paymentService.UpdatePaymentStatus(ctx, idempotencyKey, status); err != nil {
			log.Printf("Failed to update payment %s: %v", idempotencyKey, err)
			continue
		}

		log.Printf("Updated payment %s to status %s", idempotencyKey, status)
	}

	// Archive the processed file
	archivePath := filepath.Join(w.bankFolder, "processed_"+filepath.Base(filePath))
	if err := os.Rename(filePath, archivePath); err != nil {
		log.Printf("Warning: failed to archive file: %v", err)
	}

	return nil
}

// Close stops the watcher
func (w *BankResponseWatcher) Close() error {
	return w.watcher.Close()
}
