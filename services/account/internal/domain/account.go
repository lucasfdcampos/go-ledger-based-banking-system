package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Account represents a bank account aggregate root
type Account struct {
	ID            uuid.UUID
	AccountNumber AccountNumber
	CustomerID    uuid.UUID
	AccountType   AccountType
	Currency      Currency
	Status        AccountStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Version       int // For optimistic locking
}

// NewAccount creates a new account with validation
func NewAccount(
	customerID uuid.UUID,
	accountType AccountType,
	currency Currency,
) (*Account, error) {
	if customerID == uuid.Nil {
		return nil, ErrInvalidCustomerID
	}

	if err := accountType.Validate(); err != nil {
		return nil, err
	}

	if err := currency.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()
	accountNumber, err := GenerateAccountNumber()
	if err != nil {
		return nil, err
	}

	return &Account{
		ID:            uuid.New(),
		AccountNumber: accountNumber,
		CustomerID:    customerID,
		AccountType:   accountType,
		Currency:      currency,
		Status:        AccountStatusActive,
		CreatedAt:     now,
		UpdatedAt:     now,
		Version:       1,
	}, nil
}

// Freeze freezes the account (e.g., suspicious activity)
func (a *Account) Freeze(reason string) error {
	if a.Status == AccountStatusClosed {
		return ErrAccountClosed
	}

	if a.Status == AccountStatusFrozen {
		return ErrAccountAlreadyFrozen
	}

	a.Status = AccountStatusFrozen
	a.UpdatedAt = time.Now()
	a.Version++

	return nil
}

// Activate activates a frozen account
func (a *Account) Activate() error {
	if a.Status == AccountStatusClosed {
		return ErrAccountClosed
	}

	if a.Status == AccountStatusActive {
		return ErrAccountAlreadyActive
	}

	a.Status = AccountStatusActive
	a.UpdatedAt = time.Now()
	a.Version++

	return nil
}

// Close closes the account permanently
func (a *Account) Close(reason string) error {
	if a.Status == AccountStatusClosed {
		return ErrAccountAlreadyClosed
	}

	// Business rule: Can only close if balance is zero
	// This will be enforced by the application layer

	a.Status = AccountStatusClosed
	a.UpdatedAt = time.Now()
	a.Version++

	return nil
}

// IsActive checks if account can perform transactions
func (a *Account) IsActive() bool {
	return a.Status == AccountStatusActive
}

// CanDebit checks if account can be debited
func (a *Account) CanDebit() error {
	if a.Status == AccountStatusClosed {
		return ErrAccountClosed
	}

	if a.Status == AccountStatusFrozen {
		return ErrAccountFrozen
	}

	return nil
}

// CanCredit checks if account can be credited
func (a *Account) CanCredit() error {
	if a.Status == AccountStatusClosed {
		return ErrAccountClosed
	}

	// Note: Frozen accounts can still receive credits (e.g., reversals)
	return nil
}

// Domain errors
var (
	ErrInvalidCustomerID     = errors.New("invalid customer ID")
	ErrAccountClosed         = errors.New("account is closed")
	ErrAccountFrozen         = errors.New("account is frozen")
	ErrAccountAlreadyFrozen  = errors.New("account is already frozen")
	ErrAccountAlreadyActive  = errors.New("account is already active")
	ErrAccountAlreadyClosed  = errors.New("account is already closed")
	ErrAccountNotFound       = errors.New("account not found")
	ErrDuplicateAccount      = errors.New("account already exists")
)
