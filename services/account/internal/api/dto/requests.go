package dto

import (
	"time"

	"github.com/banking/services/account/internal/domain"
)

// CreateAccountRequest represents the HTTP request to create an account
type CreateAccountRequest struct {
	CustomerID     string `json:"customer_id" validate:"required,uuid"`
	AccountType    string `json:"account_type" validate:"required,oneof=CHECKING SAVINGS"`
	Currency       string `json:"currency" validate:"required,len=3"`
	IdempotencyKey string `json:"idempotency_key" validate:"required,uuid"`
}

// CreateAccountResponse represents the HTTP response for account creation
type CreateAccountResponse struct {
	AccountID     string    `json:"account_id"`
	AccountNumber string    `json:"account_number"`
	CustomerID    string    `json:"customer_id"`
	AccountType   string    `json:"account_type"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// GetAccountResponse represents the HTTP response for getting an account
type GetAccountResponse struct {
	AccountID     string    `json:"account_id"`
	AccountNumber string    `json:"account_number"`
	CustomerID    string    `json:"customer_id"`
	AccountType   string    `json:"account_type"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Version       int       `json:"version"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// ToAccountResponse converts a domain Account to GetAccountResponse
func ToAccountResponse(account *domain.Account) *GetAccountResponse {
	return &GetAccountResponse{
		AccountID:     account.ID.String(),
		AccountNumber: account.AccountNumber.String(),
		CustomerID:    account.CustomerID.String(),
		AccountType:   account.AccountType.String(),
		Currency:      account.Currency.String(),
		Status:        account.Status.String(),
		CreatedAt:     account.CreatedAt,
		UpdatedAt:     account.UpdatedAt,
		Version:       account.Version,
	}
}

// ToCreateAccountResponse converts a domain Account to CreateAccountResponse
func ToCreateAccountResponse(account *domain.Account) *CreateAccountResponse {
	return &CreateAccountResponse{
		AccountID:     account.ID.String(),
		AccountNumber: account.AccountNumber.String(),
		CustomerID:    account.CustomerID.String(),
		AccountType:   account.AccountType.String(),
		Currency:      account.Currency.String(),
		Status:        account.Status.String(),
		CreatedAt:     account.CreatedAt,
	}
}
