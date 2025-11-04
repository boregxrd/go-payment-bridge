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

const dirPerm = 0755 // Directory permissions (rwxr-xr-x)

// Watches for bank response files and updates payment status
type BankResponseWatcher struct {
	bankFolder     string
	paymentService PaymentService
	watcher        *fsnotify.Watcher
}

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

// Begins watching the bank folder for response files
func (w *BankResponseWatcher) Start(ctx context.Context) error {
	// Ensure bank folder exists
	if err := os.MkdirAll(w.bankFolder, dirPerm); err != nil {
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

func (w *BankResponseWatcher) processBankResponse(ctx context.Context, filePath string) error {
	records, err := w.readCSV(filePath)
	if err != nil {
		return err
	}

	w.processRecords(ctx, records)
	w.archiveFile(filePath)

	return nil
}

func (w *BankResponseWatcher) readCSV(filePath string) ([][]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("invalid CSV: no data rows")
	}

	return records, nil
}

func (w *BankResponseWatcher) processRecords(ctx context.Context, records [][]string) {
	for i := 1; i < len(records); i++ {
		w.processRecord(ctx, records[i])
	}
}

func (w *BankResponseWatcher) processRecord(ctx context.Context, record []string) {
	if len(record) < 2 {
		log.Printf("Skipping invalid record: %v", record)
		return
	}

	idempotencyKey := strings.TrimSpace(record[0])
	statusStr := strings.TrimSpace(record[1])

	status, err := parsePaymentStatus(statusStr)
	if err != nil {
		log.Printf("Unknown status '%s' for payment %s", statusStr, idempotencyKey)
		return
	}

	if err := w.paymentService.UpdatePaymentStatus(ctx, idempotencyKey, status); err != nil {
		log.Printf("Failed to update payment %s: %v", idempotencyKey, err)
		return
	}

	log.Printf("Updated payment %s to status %s", idempotencyKey, status)
}

func parsePaymentStatus(statusStr string) (model.PaymentStatus, error) {
	switch strings.ToUpper(statusStr) {
	case "PROCESSED":
		return model.PaymentStatusProcessed, nil
	case "REJECTED":
		return model.PaymentStatusRejected, nil
	default:
		return "", fmt.Errorf("unknown status: %s", statusStr)
	}
}

func (w *BankResponseWatcher) archiveFile(filePath string) {
	archivePath := filepath.Join(w.bankFolder, "processed_"+filepath.Base(filePath))
	if err := os.Rename(filePath, archivePath); err != nil {
		log.Printf("Warning: failed to archive file: %v", err)
	}
}

// Close stops the watcher
func (w *BankResponseWatcher) Close() error {
	return w.watcher.Close()
}
