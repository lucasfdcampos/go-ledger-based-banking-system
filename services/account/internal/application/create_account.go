package application

import (
	"context"
	"fmt"

	"github.com/banking/services/account/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("account-service")

// CreateAccountCommand represents the input for creating an account
type CreateAccountCommand struct {
	CustomerID     uuid.UUID
	AccountType    domain.AccountType
	Currency       domain.Currency
	IdempotencyKey string
}

// CreateAccountResult represents the output of account creation
type CreateAccountResult struct {
	Account *domain.Account
}

// CreateAccountUseCase handles account creation
type CreateAccountUseCase struct {
	repo      domain.AccountRepository
	publisher domain.EventPublisher
}

// NewCreateAccountUseCase creates a new use case instance
func NewCreateAccountUseCase(
	repo domain.AccountRepository,
	publisher domain.EventPublisher,
) *CreateAccountUseCase {
	return &CreateAccountUseCase{
		repo:      repo,
		publisher: publisher,
	}
}

// Execute executes the create account use case
func (uc *CreateAccountUseCase) Execute(
	ctx context.Context,
	cmd CreateAccountCommand,
) (*CreateAccountResult, error) {
	ctx, span := tracer.Start(ctx, "CreateAccountUseCase.Execute",
		trace.WithAttributes(
			attribute.String("customer_id", cmd.CustomerID.String()),
			attribute.String("account_type", cmd.AccountType.String()),
			attribute.String("currency", cmd.Currency.String()),
			attribute.String("idempotency_key", cmd.IdempotencyKey),
		),
	)
	defer span.End()

	// Step 1: Validate command
	if err := uc.validateCommand(cmd); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("invalid command: %w", err)
	}

	// Step 2: Check idempotency (if account with same idempotency key exists)
	// TODO: Implement idempotency check in Stage 7

	// Step 3: Create account domain entity
	account, err := domain.NewAccount(
		cmd.CustomerID,
		cmd.AccountType,
		cmd.Currency,
	)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to create account entity: %w", err)
	}

	span.SetAttributes(
		attribute.String("account_id", account.ID.String()),
		attribute.String("account_number", account.AccountNumber.String()),
	)

	// Step 4: Check if account number already exists (collision check)
	exists, err := uc.repo.ExistsByAccountNumber(ctx, account.AccountNumber)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to check account number existence: %w", err)
	}

	if exists {
		// Extremely rare - regenerate account number
		// In production, implement retry logic
		span.RecordError(domain.ErrDuplicateAccount)
		return nil, domain.ErrDuplicateAccount
	}

	// Step 5: Persist account to database
	if err := uc.repo.Create(ctx, account); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to persist account: %w", err)
	}

	// Step 6: Publish domain event (AccountCreated)
	if err := uc.publisher.PublishAccountCreated(ctx, account); err != nil {
		span.RecordError(err)
		// Log error but don't fail the request
		// The outbox pattern will retry publishing
		// TODO: Implement proper error handling in Stage 8
		fmt.Printf("WARNING: Failed to publish AccountCreated event: %v\n", err)
	}

	span.SetAttributes(attribute.Bool("success", true))

	return &CreateAccountResult{
		Account: account,
	}, nil
}

// validateCommand validates the create account command
func (uc *CreateAccountUseCase) validateCommand(cmd CreateAccountCommand) error {
	if cmd.CustomerID == uuid.Nil {
		return fmt.Errorf("customer_id is required")
	}

	if err := cmd.AccountType.Validate(); err != nil {
		return fmt.Errorf("invalid account_type: %w", err)
	}

	if err := cmd.Currency.Validate(); err != nil {
		return fmt.Errorf("invalid currency: %w", err)
	}

	if cmd.IdempotencyKey == "" {
		return fmt.Errorf("idempotency_key is required")
	}

	return nil
}
