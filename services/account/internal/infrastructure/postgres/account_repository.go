package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/banking/services/account/internal/domain"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("account-repository")

// AccountRepository implements the domain.AccountRepository interface
type AccountRepository struct {
	db *sql.DB
}

// NewAccountRepository creates a new Postgres account repository
func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{
		db: db,
	}
}

// Create creates a new account in the database
func (r *AccountRepository) Create(ctx context.Context, account *domain.Account) error {
	ctx, span := tracer.Start(ctx, "AccountRepository.Create",
		trace.WithAttributes(
			attribute.String("account_id", account.ID.String()),
			attribute.String("account_number", account.AccountNumber.String()),
		),
	)
	defer span.End()

	query := `
		INSERT INTO accounts (
			id, account_number, customer_id, account_type, 
			currency, status, created_at, updated_at, version
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		account.ID,
		account.AccountNumber.String(),
		account.CustomerID,
		account.AccountType.String(),
		account.Currency.String(),
		account.Status.String(),
		account.CreatedAt,
		account.UpdatedAt,
		account.Version,
	)

	if err != nil {
		// Check for unique constraint violation
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				span.RecordError(domain.ErrDuplicateAccount)
				return domain.ErrDuplicateAccount
			}
		}
		span.RecordError(err)
		return fmt.Errorf("failed to insert account: %w", err)
	}

	return nil
}

// FindByID retrieves an account by ID
func (r *AccountRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	ctx, span := tracer.Start(ctx, "AccountRepository.FindByID",
		trace.WithAttributes(
			attribute.String("account_id", id.String()),
		),
	)
	defer span.End()

	query := `
		SELECT id, account_number, customer_id, account_type, 
		       currency, status, created_at, updated_at, version
		FROM accounts
		WHERE id = $1
	`

	var (
		accountNumber string
		accountType   string
		currency      string
		status        string
		createdAt     time.Time
		updatedAt     time.Time
		version       int
		customerID    uuid.UUID
	)

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&id,
		&accountNumber,
		&customerID,
		&accountType,
		&currency,
		&status,
		&createdAt,
		&updatedAt,
		&version,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		span.RecordError(err)
		return nil, fmt.Errorf("failed to query account: %w", err)
	}

	accNum, err := domain.NewAccountNumber(accountNumber)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("invalid account number in database: %w", err)
	}

	account := &domain.Account{
		ID:            id,
		AccountNumber: accNum,
		CustomerID:    customerID,
		AccountType:   domain.AccountType(accountType),
		Currency:      domain.Currency(currency),
		Status:        domain.AccountStatus(status),
		CreatedAt:     createdAt,
		UpdatedAt:     updatedAt,
		Version:       version,
	}

	return account, nil
}

// FindByAccountNumber retrieves an account by account number
func (r *AccountRepository) FindByAccountNumber(
	ctx context.Context,
	accountNumber domain.AccountNumber,
) (*domain.Account, error) {
	ctx, span := tracer.Start(ctx, "AccountRepository.FindByAccountNumber",
		trace.WithAttributes(
			attribute.String("account_number", accountNumber.String()),
		),
	)
	defer span.End()

	query := `
		SELECT id, account_number, customer_id, account_type, 
		       currency, status, created_at, updated_at, version
		FROM accounts
		WHERE account_number = $1
	`

	var (
		id          uuid.UUID
		accNum      string
		customerID  uuid.UUID
		accountType string
		currency    string
		status      string
		createdAt   time.Time
		updatedAt   time.Time
		version     int
	)

	err := r.db.QueryRowContext(ctx, query, accountNumber.String()).Scan(
		&id,
		&accNum,
		&customerID,
		&accountType,
		&currency,
		&status,
		&createdAt,
		&updatedAt,
		&version,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		span.RecordError(err)
		return nil, fmt.Errorf("failed to query account: %w", err)
	}

	account := &domain.Account{
		ID:            id,
		AccountNumber: accountNumber,
		CustomerID:    customerID,
		AccountType:   domain.AccountType(accountType),
		Currency:      domain.Currency(currency),
		Status:        domain.AccountStatus(status),
		CreatedAt:     createdAt,
		UpdatedAt:     updatedAt,
		Version:       version,
	}

	return account, nil
}

// FindByCustomerID retrieves all accounts for a customer
func (r *AccountRepository) FindByCustomerID(
	ctx context.Context,
	customerID uuid.UUID,
) ([]*domain.Account, error) {
	ctx, span := tracer.Start(ctx, "AccountRepository.FindByCustomerID",
		trace.WithAttributes(
			attribute.String("customer_id", customerID.String()),
		),
	)
	defer span.End()

	query := `
		SELECT id, account_number, customer_id, account_type, 
		       currency, status, created_at, updated_at, version
		FROM accounts
		WHERE customer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, customerID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to query accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*domain.Account

	for rows.Next() {
		var (
			id            uuid.UUID
			accountNumber string
			custID        uuid.UUID
			accountType   string
			currency      string
			status        string
			createdAt     time.Time
			updatedAt     time.Time
			version       int
		)

		if err := rows.Scan(
			&id,
			&accountNumber,
			&custID,
			&accountType,
			&currency,
			&status,
			&createdAt,
			&updatedAt,
			&version,
		); err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("failed to scan account row: %w", err)
		}

		accNum, err := domain.NewAccountNumber(accountNumber)
		if err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("invalid account number in database: %w", err)
		}

		account := &domain.Account{
			ID:            id,
			AccountNumber: accNum,
			CustomerID:    custID,
			AccountType:   domain.AccountType(accountType),
			Currency:      domain.Currency(currency),
			Status:        domain.AccountStatus(status),
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			Version:       version,
		}

		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("error iterating account rows: %w", err)
	}

	span.SetAttributes(attribute.Int("account_count", len(accounts)))

	return accounts, nil
}

// Update updates an existing account
func (r *AccountRepository) Update(ctx context.Context, account *domain.Account) error {
	ctx, span := tracer.Start(ctx, "AccountRepository.Update",
		trace.WithAttributes(
			attribute.String("account_id", account.ID.String()),
			attribute.Int("version", account.Version),
		),
	)
	defer span.End()

	query := `
		UPDATE accounts
		SET status = $1, updated_at = $2, version = $3
		WHERE id = $4 AND version = $5
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		account.Status.String(),
		account.UpdatedAt,
		account.Version,
		account.ID,
		account.Version-1, // Optimistic locking
	)

	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to update account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		// Version mismatch or account not found
		err := errors.New("optimistic lock error: account was modified by another transaction")
		span.RecordError(err)
		return err
	}

	return nil
}

// Delete soft-deletes an account
func (r *AccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	ctx, span := tracer.Start(ctx, "AccountRepository.Delete",
		trace.WithAttributes(
			attribute.String("account_id", id.String()),
		),
	)
	defer span.End()

	// In production, implement soft delete
	// For now, we'll just update status to CLOSED
	query := `
		UPDATE accounts
		SET status = 'CLOSED', updated_at = $1
		WHERE id = $2
	`

	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to delete account: %w", err)
	}

	return nil
}

// ExistsByAccountNumber checks if an account number already exists
func (r *AccountRepository) ExistsByAccountNumber(
	ctx context.Context,
	accountNumber domain.AccountNumber,
) (bool, error) {
	ctx, span := tracer.Start(ctx, "AccountRepository.ExistsByAccountNumber",
		trace.WithAttributes(
			attribute.String("account_number", accountNumber.String()),
		),
	)
	defer span.End()

	query := `SELECT EXISTS(SELECT 1 FROM accounts WHERE account_number = $1)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, accountNumber.String()).Scan(&exists)
	if err != nil {
		span.RecordError(err)
		return false, fmt.Errorf("failed to check account existence: %w", err)
	}

	span.SetAttributes(attribute.Bool("exists", exists))

	return exists, nil
}
