package handler

import (
	"encoding/json"
	"mambu-payments/internal/model"
	"mambu-payments/internal/service/payment"
	"net/http"
)

// PaymentHandler handles payment-related HTTP requests
// Following Single Responsibility - HTTP request/response handling
type PaymentHandler struct {
	paymentService payment.PaymentService
}

// NewPaymentHandler creates a new payment handler
// Following Dependency Inversion - depends on service interface
func NewPaymentHandler(paymentService payment.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

// CreatePayment handles POST /payments endpoint
func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req model.PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Process payment through service layer
	payment, err := h.paymentService.ProcessPayment(r.Context(), &req)
	if err != nil {
		// Check if it's a validation error
		if isValidationError(err) {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		// Internal server error for other errors
		respondWithError(w, http.StatusInternalServerError, "Failed to process payment: "+err.Error())
		return
	}

	// Respond with success
	respondWithJSON(w, http.StatusOK, payment)
}

// respondWithJSON writes a JSON response
func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondWithError writes an error response
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

// isValidationError checks if an error is a validation error
func isValidationError(err error) bool {
	// Check if error message contains "validation"
	return err != nil && (len(err.Error()) >= 10 && err.Error()[:10] == "validation")
}
