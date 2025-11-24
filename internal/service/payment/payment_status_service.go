package payment

import (
	"context"
	"encoding/csv"
	"fmt"
	"go-payment-bridge/internal/model"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

const dirPerm = 0755 // Directory permissions (rwxr-xr-x)

type BankResponseWatcher struct {
	bankFolder     string
	archiveFolder  string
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
		archiveFolder:  filepath.Join(bankFolder, "archive"),
		paymentService: paymentService,
		watcher:        watcher,
	}, nil
}

func (w *BankResponseWatcher) Start(ctx context.Context) error {
	// Ensure bank and archive folders exist
	if err := os.MkdirAll(w.bankFolder, dirPerm); err != nil {
		return fmt.Errorf("failed to create bank folder: %w", err)
	}

	if err := os.MkdirAll(w.archiveFolder, dirPerm); err != nil {
		return fmt.Errorf("failed to create archive folder: %w", err)
	}

	// Add bank folder to watcher
	if err := w.watcher.Add(w.bankFolder); err != nil {
		return fmt.Errorf("failed to watch bank folder: %w", err)
	}

	log.Printf("Started watching bank folder: %s", w.bankFolder)
	log.Printf("Archive folder: %s", w.archiveFolder)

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
			// Ignore files that start with "processed_" to prevent infinite loops
			if (event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Write == fsnotify.Write) &&
				strings.HasSuffix(strings.ToLower(event.Name), ".csv") &&
				!strings.HasPrefix(filepath.Base(event.Name), "processed_") {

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
	// Check if file still exists (may have been processed by duplicate event)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // File already processed, ignore silently
	}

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
	archivePath := filepath.Join(w.archiveFolder, filepath.Base(filePath))
	if err := os.Rename(filePath, archivePath); err != nil {
		log.Printf("Warning: failed to archive file: %v", err)
	} else {
		log.Printf("Archived file to: %s", archivePath)
	}
}

// Close stops the watcher
func (w *BankResponseWatcher) Close() error {
	return w.watcher.Close()
}
