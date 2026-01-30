package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
)

// AccountNumber is a value object representing a unique account identifier
type AccountNumber struct {
	value string
}

// NewAccountNumber creates a validated account number
func NewAccountNumber(value string) (AccountNumber, error) {
	if !isValidAccountNumber(value) {
		return AccountNumber{}, errors.New("invalid account number format")
	}

	return AccountNumber{value: value}, nil
}

// GenerateAccountNumber generates a new unique account number
// Format: ACC-XXXXXXXXXX (10 digits)
func GenerateAccountNumber() (AccountNumber, error) {
	// Generate 10 random digits
	max := big.NewInt(9999999999)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return AccountNumber{}, err
	}

	value := fmt.Sprintf("ACC-%010d", n.Int64())
	return AccountNumber{value: value}, nil
}

// String returns the string representation
func (a AccountNumber) String() string {
	return a.value
}

// Value returns the raw value
func (a AccountNumber) Value() string {
	return a.value
}

// isValidAccountNumber validates account number format
func isValidAccountNumber(value string) bool {
	// Format: ACC-XXXXXXXXXX (ACC- followed by 10 digits)
	pattern := `^ACC-\d{10}$`
	matched, _ := regexp.MatchString(pattern, value)
	return matched
}

// AccountType represents the type of account
type AccountType string

const (
	AccountTypeChecking AccountType = "CHECKING"
	AccountTypeSavings  AccountType = "SAVINGS"
)

// Validate validates the account type
func (at AccountType) Validate() error {
	switch at {
	case AccountTypeChecking, AccountTypeSavings:
		return nil
	default:
		return errors.New("invalid account type")
	}
}

// String returns the string representation
func (at AccountType) String() string {
	return string(at)
}

// AccountStatus represents the status of an account
type AccountStatus string

const (
	AccountStatusActive AccountStatus = "ACTIVE"
	AccountStatusFrozen AccountStatus = "FROZEN"
	AccountStatusClosed AccountStatus = "CLOSED"
)

// Validate validates the account status
func (as AccountStatus) Validate() error {
	switch as {
	case AccountStatusActive, AccountStatusFrozen, AccountStatusClosed:
		return nil
	default:
		return errors.New("invalid account status")
	}
}

// String returns the string representation
func (as AccountStatus) String() string {
	return string(as)
}

// Currency represents a currency code (ISO 4217)
type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencyGBP Currency = "GBP"
	CurrencyBRL Currency = "BRL"
)

// Validate validates the currency
func (c Currency) Validate() error {
	switch c {
	case CurrencyUSD, CurrencyEUR, CurrencyGBP, CurrencyBRL:
		return nil
	default:
		return errors.New("unsupported currency")
	}
}

// String returns the string representation
func (c Currency) String() string {
	return string(c)
}

// Money represents a monetary amount with currency
type Money struct {
	Amount   string // Decimal as string to avoid precision loss
	Currency Currency
}

// NewMoney creates a new Money value object
func NewMoney(amount string, currency Currency) (Money, error) {
	if err := currency.Validate(); err != nil {
		return Money{}, err
	}

	// TODO: Validate amount format (decimal with max 4 decimal places)
	// For now, we'll accept any string

	return Money{
		Amount:   amount,
		Currency: currency,
	}, nil
}

// IsZero checks if the amount is zero
func (m Money) IsZero() bool {
	return m.Amount == "0" || m.Amount == "0.0" || m.Amount == "0.00" || m.Amount == "0.000" || m.Amount == "0.0000"
}

// IsPositive checks if the amount is positive
func (m Money) IsPositive() bool {
	// Simple check - in production, use decimal library
	return len(m.Amount) > 0 && m.Amount[0] != '-' && !m.IsZero()
}
