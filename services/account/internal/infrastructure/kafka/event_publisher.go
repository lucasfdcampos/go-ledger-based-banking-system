package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/banking/services/account/internal/domain"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("event-publisher")

// EventPublisher implements the domain.EventPublisher interface
type EventPublisher struct {
	writer *kafka.Writer
}

// NewEventPublisher creates a new Kafka event publisher
func NewEventPublisher(brokers []string) *EventPublisher {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll, // Wait for all replicas
		Async:        false,            // Synchronous for reliability
		Compression:  kafka.Snappy,
		MaxAttempts:  3,
		BatchTimeout: 10 * time.Millisecond,
	}

	return &EventPublisher{
		writer: writer,
	}
}

// Close closes the Kafka writer
func (p *EventPublisher) Close() error {
	return p.writer.Close()
}

// AccountCreatedEvent represents the event payload
type AccountCreatedEvent struct {
	EventID       string    `json:"event_id"`
	AccountID     string    `json:"account_id"`
	AccountNumber string    `json:"account_number"`
	CustomerID    string    `json:"customer_id"`
	AccountType   string    `json:"account_type"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	Metadata      Metadata  `json:"metadata"`
}

// AccountStatusChangedEvent represents the status change event payload
type AccountStatusChangedEvent struct {
	EventID   string    `json:"event_id"`
	AccountID string    `json:"account_id"`
	OldStatus string    `json:"old_status"`
	NewStatus string    `json:"new_status"`
	Reason    string    `json:"reason"`
	ChangedAt time.Time `json:"changed_at"`
	Metadata  Metadata  `json:"metadata"`
}

// AccountClosedEvent represents the account closed event payload
type AccountClosedEvent struct {
	EventID   string    `json:"event_id"`
	AccountID string    `json:"account_id"`
	Reason    string    `json:"reason"`
	ClosedAt  time.Time `json:"closed_at"`
	Metadata  Metadata  `json:"metadata"`
}

// Metadata contains tracing and correlation information
type Metadata struct {
	CorrelationID string    `json:"correlation_id"`
	CausationID   string    `json:"causation_id"`
	TraceID       string    `json:"trace_id"`
	SpanID        string    `json:"span_id"`
	Timestamp     time.Time `json:"timestamp"`
	Version       int       `json:"version"`
}

// PublishAccountCreated publishes an account created event
func (p *EventPublisher) PublishAccountCreated(
	ctx context.Context,
	account *domain.Account,
) error {
	ctx, span := tracer.Start(ctx, "EventPublisher.PublishAccountCreated",
		trace.WithAttributes(
			attribute.String("account_id", account.ID.String()),
			attribute.String("account_number", account.AccountNumber.String()),
		),
	)
	defer span.End()

	event := AccountCreatedEvent{
		EventID:       uuid.New().String(),
		AccountID:     account.ID.String(),
		AccountNumber: account.AccountNumber.String(),
		CustomerID:    account.CustomerID.String(),
		AccountType:   account.AccountType.String(),
		Currency:      account.Currency.String(),
		Status:        account.Status.String(),
		CreatedAt:     account.CreatedAt,
		Metadata:      extractMetadata(ctx, account.Version),
	}

	return p.publishEvent(ctx, "account.created", account.ID.String(), event)
}

// PublishAccountStatusChanged publishes an account status changed event
func (p *EventPublisher) PublishAccountStatusChanged(
	ctx context.Context,
	account *domain.Account,
	oldStatus domain.AccountStatus,
) error {
	ctx, span := tracer.Start(ctx, "EventPublisher.PublishAccountStatusChanged",
		trace.WithAttributes(
			attribute.String("account_id", account.ID.String()),
			attribute.String("old_status", oldStatus.String()),
			attribute.String("new_status", account.Status.String()),
		),
	)
	defer span.End()

	event := AccountStatusChangedEvent{
		EventID:   uuid.New().String(),
		AccountID: account.ID.String(),
		OldStatus: oldStatus.String(),
		NewStatus: account.Status.String(),
		Reason:    "", // TODO: Add reason parameter
		ChangedAt: account.UpdatedAt,
		Metadata:  extractMetadata(ctx, account.Version),
	}

	return p.publishEvent(ctx, "account.status.changed", account.ID.String(), event)
}

// PublishAccountClosed publishes an account closed event
func (p *EventPublisher) PublishAccountClosed(
	ctx context.Context,
	account *domain.Account,
	reason string,
) error {
	ctx, span := tracer.Start(ctx, "EventPublisher.PublishAccountClosed",
		trace.WithAttributes(
			attribute.String("account_id", account.ID.String()),
			attribute.String("reason", reason),
		),
	)
	defer span.End()

	event := AccountClosedEvent{
		EventID:   uuid.New().String(),
		AccountID: account.ID.String(),
		Reason:    reason,
		ClosedAt:  account.UpdatedAt,
		Metadata:  extractMetadata(ctx, account.Version),
	}

	return p.publishEvent(ctx, "account.closed", account.ID.String(), event)
}

// publishEvent publishes an event to Kafka
func (p *EventPublisher) publishEvent(
	ctx context.Context,
	topic string,
	key string,
	event interface{},
) error {
	ctx, span := tracer.Start(ctx, "EventPublisher.publishEvent",
		trace.WithAttributes(
			attribute.String("topic", topic),
			attribute.String("key", key),
		),
	)
	defer span.End()

	// Serialize event to JSON
	value, err := json.Marshal(event)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Create Kafka message
	message := kafka.Message{
		Topic: topic,
		Key:   []byte(key), // Use account ID as key for partitioning
		Value: value,
		Headers: []kafka.Header{
			{Key: "event_type", Value: []byte(topic)},
			{Key: "content_type", Value: []byte("application/json")},
		},
		Time: time.Now(),
	}

	// Inject trace context into headers
	if spanCtx := trace.SpanContextFromContext(ctx); spanCtx.IsValid() {
		message.Headers = append(message.Headers,
			kafka.Header{Key: "trace_id", Value: []byte(spanCtx.TraceID().String())},
			kafka.Header{Key: "span_id", Value: []byte(spanCtx.SpanID().String())},
		)
	}

	// Write message to Kafka
	err = p.writer.WriteMessages(ctx, message)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to write message to Kafka: %w", err)
	}

	span.SetAttributes(
		attribute.Int("message_size", len(value)),
		attribute.Bool("success", true),
	)

	return nil
}

// extractMetadata extracts metadata from context for event correlation
func extractMetadata(ctx context.Context, version int) Metadata {
	metadata := Metadata{
		CorrelationID: uuid.New().String(), // TODO: Extract from context
		CausationID:   uuid.New().String(), // TODO: Extract from context
		Timestamp:     time.Now(),
		Version:       version,
	}

	// Extract trace context
	if spanCtx := trace.SpanContextFromContext(ctx); spanCtx.IsValid() {
		metadata.TraceID = spanCtx.TraceID().String()
		metadata.SpanID = spanCtx.SpanID().String()
	}

	return metadata
}
