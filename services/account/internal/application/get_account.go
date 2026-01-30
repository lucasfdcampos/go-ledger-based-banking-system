package application

import (
	"context"
	"fmt"

	"github.com/banking/services/account/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// GetAccountQuery represents the input for getting an account
type GetAccountQuery struct {
	AccountID uuid.UUID
}

// GetAccountResult represents the output of getting an account
type GetAccountResult struct {
	Account *domain.Account
}

// GetAccountUseCase handles account retrieval
type GetAccountUseCase struct {
	repo domain.AccountRepository
}

// NewGetAccountUseCase creates a new use case instance
func NewGetAccountUseCase(repo domain.AccountRepository) *GetAccountUseCase {
	return &GetAccountUseCase{
		repo: repo,
	}
}

// Execute executes the get account use case
func (uc *GetAccountUseCase) Execute(
	ctx context.Context,
	query GetAccountQuery,
) (*GetAccountResult, error) {
	ctx, span := tracer.Start(ctx, "GetAccountUseCase.Execute",
		trace.WithAttributes(
			attribute.String("account_id", query.AccountID.String()),
		),
	)
	defer span.End()

	// Validate query
	if query.AccountID == uuid.Nil {
		err := fmt.Errorf("account_id is required")
		span.RecordError(err)
		return nil, err
	}

	// Retrieve account from repository
	account, err := uc.repo.FindByID(ctx, query.AccountID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	if account == nil {
		span.RecordError(domain.ErrAccountNotFound)
		return nil, domain.ErrAccountNotFound
	}

	span.SetAttributes(
		attribute.String("account_number", account.AccountNumber.String()),
		attribute.String("status", account.Status.String()),
	)

	return &GetAccountResult{
		Account: account,
	}, nil
}

// GetAccountByNumberQuery represents the input for getting an account by number
type GetAccountByNumberQuery struct {
	AccountNumber domain.AccountNumber
}

// GetAccountByNumberUseCase handles account retrieval by account number
type GetAccountByNumberUseCase struct {
	repo domain.AccountRepository
}

// NewGetAccountByNumberUseCase creates a new use case instance
func NewGetAccountByNumberUseCase(repo domain.AccountRepository) *GetAccountByNumberUseCase {
	return &GetAccountByNumberUseCase{
		repo: repo,
	}
}

// Execute executes the get account by number use case
func (uc *GetAccountByNumberUseCase) Execute(
	ctx context.Context,
	query GetAccountByNumberQuery,
) (*GetAccountResult, error) {
	ctx, span := tracer.Start(ctx, "GetAccountByNumberUseCase.Execute",
		trace.WithAttributes(
			attribute.String("account_number", query.AccountNumber.String()),
		),
	)
	defer span.End()

	// Retrieve account from repository
	account, err := uc.repo.FindByAccountNumber(ctx, query.AccountNumber)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}

	if account == nil {
		span.RecordError(domain.ErrAccountNotFound)
		return nil, domain.ErrAccountNotFound
	}

	span.SetAttributes(
		attribute.String("account_id", account.ID.String()),
		attribute.String("status", account.Status.String()),
	)

	return &GetAccountResult{
		Account: account,
	}, nil
}
