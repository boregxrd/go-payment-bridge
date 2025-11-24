package main

import (
	"context"
	"go-payment-bridge/config"
	"go-payment-bridge/internal/auth"
	"go-payment-bridge/internal/handler"
	"go-payment-bridge/internal/middleware"
	"go-payment-bridge/internal/repository"
	paymentservice "go-payment-bridge/internal/service/payment"
	"go-payment-bridge/internal/service/xmlgen"
	"go-payment-bridge/internal/validator"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Load configuration from environment
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Println("Starting Payment Bridge API...")

	// Initialize repository layer
	// Following Dependency Inversion - interface-based
	paymentRepo, err := repository.NewSQLitePaymentRepository(cfg.SQLiteDBLocation)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer paymentRepo.Close()
	log.Printf("Database initialized at: %s", cfg.SQLiteDBLocation)

	// Initialize validator
	paymentValidator, err := validator.NewPaymentValidator()
	if err != nil {
		log.Fatalf("Failed to initialize validator: %v", err)
	}
	log.Println("Payment validator initialized")

	// Initialize XML generator
	xmlGenerator := xmlgen.NewPaymentXMLGenerator(cfg.BankFolder)
	log.Printf("XML generator initialized with bank folder: %s", cfg.BankFolder)

	// Initialize service layer
	// Following Dependency Inversion - injecting dependencies
	paymentService := paymentservice.NewPaymentService(paymentRepo, paymentValidator, xmlGenerator)
	log.Println("Payment service initialized")

	// Initialize auth service
	authService := auth.NewBasicAuthService(cfg.HTTPUser, cfg.HTTPPassword)
	log.Println("Authentication service initialized")

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Initialize handlers
	// Following Single Responsibility - handler only does HTTP
	paymentHandler := handler.NewPaymentHandler(paymentService)
	log.Println("HTTP handlers initialized")

	// Setup HTTP routes
	mux := http.NewServeMux()

	// Apply auth middleware to payment endpoint
	// Following Open/Closed - can add more routes without modifying existing
	mux.HandleFunc("/payments", authMiddleware.RequireAuth(paymentHandler.CreatePayment))
	mux.HandleFunc("/health", healthCheckHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Initialize bank response watcher
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bankWatcher, err := paymentservice.NewBankResponseWatcher(cfg.BankFolder, paymentService)
	if err != nil {
		log.Fatalf("Failed to initialize bank watcher: %v", err)
	}
	defer bankWatcher.Close()

	if err := bankWatcher.Start(ctx); err != nil {
		log.Fatalf("Failed to start bank watcher: %v", err)
	}

	// Start HTTP server in a goroutine
	go func() {
		log.Printf("Server listening on port %s", cfg.ServerPort)
		log.Printf("Endpoints:")
		log.Printf("  POST /payments - Create payment (requires HTTP Basic Auth)")
		log.Printf("  GET  /health   - Health check")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// healthCheckHandler provides a simple health check endpoint
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}
