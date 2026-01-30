package domain_test

import (
	"testing"

	"github.com/banking/services/account/internal/domain"
	"github.com/google/uuid"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name        string
		customerID  uuid.UUID
		accountType domain.AccountType
		currency    domain.Currency
		wantErr     bool
	}{
		{
			name:        "valid checking account",
			customerID:  uuid.New(),
			accountType: domain.AccountTypeChecking,
			currency:    domain.CurrencyUSD,
			wantErr:     false,
		},
		{
			name:        "valid savings account",
			customerID:  uuid.New(),
			accountType: domain.AccountTypeSavings,
			currency:    domain.CurrencyBRL,
			wantErr:     false,
		},
		{
			name:        "invalid customer ID",
			customerID:  uuid.Nil,
			accountType: domain.AccountTypeChecking,
			currency:    domain.CurrencyUSD,
			wantErr:     true,
		},
		{
			name:        "invalid account type",
			customerID:  uuid.New(),
			accountType: domain.AccountType("INVALID"),
			currency:    domain.CurrencyUSD,
			wantErr:     true,
		},
		{
			name:        "invalid currency",
			customerID:  uuid.New(),
			accountType: domain.AccountTypeChecking,
			currency:    domain.Currency("XXX"),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := domain.NewAccount(tt.customerID, tt.accountType, tt.currency)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewAccount() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewAccount() unexpected error: %v", err)
				return
			}

			if account == nil {
				t.Error("NewAccount() returned nil account")
				return
			}

			// Verify account properties
			if account.CustomerID != tt.customerID {
				t.Errorf("CustomerID = %v, want %v", account.CustomerID, tt.customerID)
			}

			if account.AccountType != tt.accountType {
				t.Errorf("AccountType = %v, want %v", account.AccountType, tt.accountType)
			}

			if account.Currency != tt.currency {
				t.Errorf("Currency = %v, want %v", account.Currency, tt.currency)
			}

			if account.Status != domain.AccountStatusActive {
				t.Errorf("Status = %v, want %v", account.Status, domain.AccountStatusActive)
			}

			if account.Version != 1 {
				t.Errorf("Version = %v, want 1", account.Version)
			}
		})
	}
}

func TestAccount_Freeze(t *testing.T) {
	account, _ := domain.NewAccount(uuid.New(), domain.AccountTypeChecking, domain.CurrencyUSD)

	err := account.Freeze("suspicious activity")
	if err != nil {
		t.Errorf("Freeze() unexpected error: %v", err)
	}

	if account.Status != domain.AccountStatusFrozen {
		t.Errorf("Status = %v, want %v", account.Status, domain.AccountStatusFrozen)
	}

	if account.Version != 2 {
		t.Errorf("Version = %v, want 2", account.Version)
	}

	// Try to freeze again
	err = account.Freeze("suspicious activity")
	if err != domain.ErrAccountAlreadyFrozen {
		t.Errorf("Freeze() expected ErrAccountAlreadyFrozen, got %v", err)
	}
}

func TestAccount_Activate(t *testing.T) {
	account, _ := domain.NewAccount(uuid.New(), domain.AccountTypeChecking, domain.CurrencyUSD)
	account.Freeze("test")

	err := account.Activate()
	if err != nil {
		t.Errorf("Activate() unexpected error: %v", err)
	}

	if account.Status != domain.AccountStatusActive {
		t.Errorf("Status = %v, want %v", account.Status, domain.AccountStatusActive)
	}

	// Try to activate again
	err = account.Activate()
	if err != domain.ErrAccountAlreadyActive {
		t.Errorf("Activate() expected ErrAccountAlreadyActive, got %v", err)
	}
}

func TestAccount_Close(t *testing.T) {
	account, _ := domain.NewAccount(uuid.New(), domain.AccountTypeChecking, domain.CurrencyUSD)

	err := account.Close("customer request")
	if err != nil {
		t.Errorf("Close() unexpected error: %v", err)
	}

	if account.Status != domain.AccountStatusClosed {
		t.Errorf("Status = %v, want %v", account.Status, domain.AccountStatusClosed)
	}

	// Try to close again
	err = account.Close("customer request")
	if err != domain.ErrAccountAlreadyClosed {
		t.Errorf("Close() expected ErrAccountAlreadyClosed, got %v", err)
	}

	// Try to freeze closed account
	err = account.Freeze("test")
	if err != domain.ErrAccountClosed {
		t.Errorf("Freeze() expected ErrAccountClosed, got %v", err)
	}
}

func TestAccount_CanDebit(t *testing.T) {
	tests := []struct {
		name    string
		status  domain.AccountStatus
		wantErr error
	}{
		{
			name:    "active account",
			status:  domain.AccountStatusActive,
			wantErr: nil,
		},
		{
			name:    "frozen account",
			status:  domain.AccountStatusFrozen,
			wantErr: domain.ErrAccountFrozen,
		},
		{
			name:    "closed account",
			status:  domain.AccountStatusClosed,
			wantErr: domain.ErrAccountClosed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, _ := domain.NewAccount(uuid.New(), domain.AccountTypeChecking, domain.CurrencyUSD)
			account.Status = tt.status

			err := account.CanDebit()
			if err != tt.wantErr {
				t.Errorf("CanDebit() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
