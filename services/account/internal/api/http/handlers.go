package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/banking/services/account/internal/api/dto"
	"github.com/banking/services/account/internal/application"
	"github.com/banking/services/account/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

var tracer = otel.Tracer("account-http-handler")

// AccountHandler handles HTTP requests for accounts
type AccountHandler struct {
	createAccountUC      *application.CreateAccountUseCase
	getAccountUC         *application.GetAccountUseCase
	getAccountByNumberUC *application.GetAccountByNumberUseCase
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(
	createAccountUC *application.CreateAccountUseCase,
	getAccountUC *application.GetAccountUseCase,
	getAccountByNumberUC *application.GetAccountByNumberUseCase,
) *AccountHandler {
	return &AccountHandler{
		createAccountUC:      createAccountUC,
		getAccountUC:         getAccountUC,
		getAccountByNumberUC: getAccountByNumberUC,
	}
}

// CreateAccount handles POST /accounts
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "AccountHandler.CreateAccount")
	defer span.End()

	// Parse request body
	var req dto.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		respondError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Validate request
	// TODO: Add proper validation in Stage 7

	// Parse customer ID
	customerID, err := uuid.Parse(req.CustomerID)
	if err != nil {
		span.RecordError(err)
		respondError(w, http.StatusBadRequest, "invalid customer_id", err)
		return
	}

	// Execute use case
	cmd := application.CreateAccountCommand{
		CustomerID:     customerID,
		AccountType:    domain.AccountType(req.AccountType),
		Currency:       domain.Currency(req.Currency),
		IdempotencyKey: req.IdempotencyKey,
	}

	result, err := h.createAccountUC.Execute(ctx, cmd)
	if err != nil {
		span.RecordError(err)

		// Map domain errors to HTTP status codes
		if errors.Is(err, domain.ErrDuplicateAccount) {
			respondError(w, http.StatusConflict, "account already exists", err)
			return
		}

		respondError(w, http.StatusInternalServerError, "failed to create account", err)
		return
	}

	span.SetAttributes(
		attribute.String("account_id", result.Account.ID.String()),
		attribute.String("account_number", result.Account.AccountNumber.String()),
	)

	// Respond with created account
	response := dto.ToCreateAccountResponse(result.Account)
	respondJSON(w, http.StatusCreated, response)
}

// GetAccount handles GET /accounts/{id}
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "AccountHandler.GetAccount")
	defer span.End()

	// Extract account ID from URL
	// Note: In a real app, use a router like chi or gorilla/mux
	accountIDStr := r.URL.Query().Get("id")
	if accountIDStr == "" {
		respondError(w, http.StatusBadRequest, "account_id is required", nil)
		return
	}

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		span.RecordError(err)
		respondError(w, http.StatusBadRequest, "invalid account_id", err)
		return
	}

	span.SetAttributes(attribute.String("account_id", accountID.String()))

	// Execute use case
	query := application.GetAccountQuery{
		AccountID: accountID,
	}

	result, err := h.getAccountUC.Execute(ctx, query)
	if err != nil {
		span.RecordError(err)

		if errors.Is(err, domain.ErrAccountNotFound) {
			respondError(w, http.StatusNotFound, "account not found", err)
			return
		}

		respondError(w, http.StatusInternalServerError, "failed to get account", err)
		return
	}

	// Respond with account
	response := dto.ToAccountResponse(result.Account)
	respondJSON(w, http.StatusOK, response)
}

// GetAccountByNumber handles GET /accounts/by-number/{number}
func (h *AccountHandler) GetAccountByNumber(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "AccountHandler.GetAccountByNumber")
	defer span.End()

	// Extract account number from URL
	accountNumberStr := r.URL.Query().Get("number")
	if accountNumberStr == "" {
		respondError(w, http.StatusBadRequest, "account_number is required", nil)
		return
	}

	accountNumber, err := domain.NewAccountNumber(accountNumberStr)
	if err != nil {
		span.RecordError(err)
		respondError(w, http.StatusBadRequest, "invalid account_number", err)
		return
	}

	span.SetAttributes(attribute.String("account_number", accountNumber.String()))

	// Execute use case
	query := application.GetAccountByNumberQuery{
		AccountNumber: accountNumber,
	}

	result, err := h.getAccountByNumberUC.Execute(ctx, query)
	if err != nil {
		span.RecordError(err)

		if errors.Is(err, domain.ErrAccountNotFound) {
			respondError(w, http.StatusNotFound, "account not found", err)
			return
		}

		respondError(w, http.StatusInternalServerError, "failed to get account", err)
		return
	}

	// Respond with account
	response := dto.ToAccountResponse(result.Account)
	respondJSON(w, http.StatusOK, response)
}

// HealthCheck handles GET /health
func (h *AccountHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "account-service",
	})
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error response
func respondError(w http.ResponseWriter, status int, message string, err error) {
	response := dto.ErrorResponse{
		Error:   message,
		Message: message,
	}

	if err != nil {
		response.Message = err.Error()
	}

	respondJSON(w, status, response)
}
