package domain

import (
	"context"

	"github.com/google/uuid"
)

// AccountRepository defines the interface for account persistence
// This is a port in hexagonal architecture
type AccountRepository interface {
	// Create creates a new account
	Create(ctx context.Context, account *Account) error

	// FindByID retrieves an account by ID
	FindByID(ctx context.Context, id uuid.UUID) (*Account, error)

	// FindByAccountNumber retrieves an account by account number
	FindByAccountNumber(ctx context.Context, accountNumber AccountNumber) (*Account, error)

	// FindByCustomerID retrieves all accounts for a customer
	FindByCustomerID(ctx context.Context, customerID uuid.UUID) ([]*Account, error)

	// Update updates an existing account
	Update(ctx context.Context, account *Account) error

	// Delete soft-deletes an account (should rarely be used)
	Delete(ctx context.Context, id uuid.UUID) error

	// ExistsByAccountNumber checks if an account number already exists
	ExistsByAccountNumber(ctx context.Context, accountNumber AccountNumber) (bool, error)
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	// PublishAccountCreated publishes an account created event
	PublishAccountCreated(ctx context.Context, account *Account) error

	// PublishAccountStatusChanged publishes an account status changed event
	PublishAccountStatusChanged(ctx context.Context, account *Account, oldStatus AccountStatus) error

	// PublishAccountClosed publishes an account closed event
	PublishAccountClosed(ctx context.Context, account *Account, reason string) error
}
