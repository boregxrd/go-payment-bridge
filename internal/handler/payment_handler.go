package handler

import (
	"encoding/json"
	"go-payment-bridge/internal/model"
	"go-payment-bridge/internal/service/payment"
	"net/http"
	"strings"
)

type PaymentHandler struct {
	paymentService payment.PaymentService
}

func NewPaymentHandler(paymentService payment.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

// Handles POST payment creation requests, sends them to services
func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// is it a json that can be parsed?
	var req model.PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// process payment, in services is where the validation occurs
	payment, err := h.paymentService.ProcessPayment(r.Context(), &req)
	if err != nil {
		if isValidationError(err) {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, payment)
}

// helper functions down here

func respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func isValidationError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "validation")
}
