package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/banking/services/account/internal/api/http"
	"github.com/banking/services/account/internal/application"
	"github.com/banking/services/account/internal/infrastructure/config"
	"github.com/banking/services/account/internal/infrastructure/kafka"
	"github.com/banking/services/account/internal/infrastructure/postgres"
	_ "github.com/lib/pq"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize logger: %v", err))
	}
	defer logger.Sync()

	logger.Info("Starting Account Service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Initialize tracing
	tp, err := initTracer(cfg.Tracing)
	if err != nil {
		logger.Fatal("Failed to initialize tracer", zap.Error(err))
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			logger.Error("Error shutting down tracer", zap.Error(err))
		}
	}()

	// Initialize database connection
	db, err := initDatabase(cfg.Database, logger)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	defer db.Close()

	// Initialize Kafka event publisher
	eventPublisher := kafka.NewEventPublisher(cfg.Kafka.Brokers)
	defer eventPublisher.Close()

	// Initialize repository
	accountRepo := postgres.NewAccountRepository(db)

	// Initialize use cases
	createAccountUC := application.NewCreateAccountUseCase(accountRepo, eventPublisher)
	getAccountUC := application.NewGetAccountUseCase(accountRepo)
	getAccountByNumberUC := application.NewGetAccountByNumberUseCase(accountRepo)

	// Initialize HTTP handler
	accountHandler := http.NewAccountHandler(
		createAccountUC,
		getAccountUC,
		getAccountByNumberUC,
	)

	// Initialize HTTP server
	httpServer := http.NewServer(cfg.Server.Port, accountHandler, logger)

	// Start server in goroutine
	go func() {
		if err := httpServer.Start(); err != nil {
			logger.Fatal("HTTP server failed", zap.Error(err))
		}
	}()

	logger.Info("Account Service started successfully",
		zap.Int("port", cfg.Server.Port),
		zap.String("database", cfg.Database.Host),
		zap.Strings("kafka_brokers", cfg.Kafka.Brokers),
	)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Account Service")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	logger.Info("Account Service stopped")
}

// initDatabase initializes the database connection
func initDatabase(cfg config.DatabaseConfig, logger *zap.Logger) (*sql.DB, error) {
	logger.Info("Connecting to database",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.Database),
	)

	db, err := sql.Open("postgres", cfg.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("Database connection established")

	return db, nil
}

// initTracer initializes OpenTelemetry tracing
func initTracer(cfg config.TracingConfig) (*tracesdk.TracerProvider, error) {
	// Create OTLP HTTP exporter (works with Jaeger)
	exp, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithEndpoint("localhost:4318"),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	// Create tracer provider
	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion("1.0.0"),
		)),
		tracesdk.WithSampler(tracesdk.AlwaysSample()),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)

	return tp, nil
}
