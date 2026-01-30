.PHONY: help infra-up infra-down proto-gen test lint clean

# Colors for output
CYAN := \033[0;36m
GREEN := \033[0;32m
YELLOW := \033[0;33m
NC := \033[0m # No Color

help: ## Show this help message
	@echo "$(CYAN)Banking System - Available Commands:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}'

# ==================== INFRASTRUCTURE ====================

infra-up: ## Start all infrastructure (Kafka, Postgres, Redis, Observability)
	@echo "$(CYAN)Starting infrastructure...$(NC)"
	docker-compose up -d
	@echo "$(GREEN)Waiting for services to be healthy...$(NC)"
	@sleep 15
	@echo "$(YELLOW)Creating Kafka topics...$(NC)"
	chmod +x scripts/init-kafka-topics.sh
	docker exec -it kafka /bin/bash -c "apt-get update && apt-get install -y kafkacat" || true
	./scripts/init-kafka-topics.sh
	@echo "$(GREEN)✓ Infrastructure is ready!$(NC)"
	@echo ""
	@echo "$(CYAN)Service URLs:$(NC)"
	@echo "  Kafka UI:        http://localhost:8080"
	@echo "  Jaeger UI:       http://localhost:16686"
	@echo "  Prometheus:      http://localhost:9090"
	@echo "  Grafana:         http://localhost:3000 (admin/admin)"
	@echo "  Postgres:        localhost:5432 (banking/banking123)"
	@echo "  Redis:           localhost:6379"

infra-down: ## Stop all infrastructure
	@echo "$(YELLOW)Stopping infrastructure...$(NC)"
	docker-compose down
	@echo "$(GREEN)✓ Infrastructure stopped$(NC)"

infra-clean: ## Stop infrastructure and remove volumes
	@echo "$(YELLOW)Cleaning infrastructure...$(NC)"
	docker-compose down -v
	@echo "$(GREEN)✓ Infrastructure cleaned$(NC)"

infra-logs: ## Show infrastructure logs
	docker-compose logs -f

# ==================== PROTOBUF ====================

proto-gen: ## Generate Go code from Protobuf definitions
	@echo "$(CYAN)Generating Protobuf code...$(NC)"
	@which buf > /dev/null || (echo "$(YELLOW)Installing buf...$(NC)" && go install github.com/bufbuild/buf/cmd/buf@latest)
	cd proto && buf generate
	@echo "$(GREEN)✓ Protobuf code generated$(NC)"

proto-lint: ## Lint Protobuf files
	@echo "$(CYAN)Linting Protobuf files...$(NC)"
	cd proto && buf lint

# ==================== DEVELOPMENT ====================

dev-account: ## Run account service in development mode
	@echo "$(CYAN)Starting Account Service...$(NC)"
	cd services/account && go run cmd/main.go

dev-transaction: ## Run transaction service in development mode
	@echo "$(CYAN)Starting Transaction Service...$(NC)"
	cd services/transaction && go run cmd/main.go

dev-ledger: ## Run ledger service in development mode
	@echo "$(CYAN)Starting Ledger Service...$(NC)"
	cd services/ledger && go run cmd/main.go

dev-balance: ## Run balance projection service in development mode
	@echo "$(CYAN)Starting Balance Projection Service...$(NC)"
	cd services/balance-projection && go run cmd/main.go

# ==================== TESTING ====================

test: ## Run all tests
	@echo "$(CYAN)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out ./...
	@echo "$(GREEN)✓ Tests completed$(NC)"

test-integration: ## Run integration tests
	@echo "$(CYAN)Running integration tests...$(NC)"
	go test -v -tags=integration ./...

test-coverage: test ## Show test coverage
	go tool cover -html=coverage.out

# ==================== CODE QUALITY ====================

lint: ## Run linters
	@echo "$(CYAN)Running linters...$(NC)"
	@which golangci-lint > /dev/null || (echo "$(YELLOW)Installing golangci-lint...$(NC)" && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...
	@echo "$(GREEN)✓ Linting completed$(NC)"

fmt: ## Format code
	@echo "$(CYAN)Formatting code...$(NC)"
	go fmt ./...
	@echo "$(GREEN)✓ Code formatted$(NC)"

# ==================== DATABASE ====================

db-migrate-up: ## Run database migrations
	@echo "$(CYAN)Running migrations...$(NC)"
	# Will be implemented in later stages
	@echo "$(YELLOW)Not implemented yet$(NC)"

db-migrate-down: ## Rollback database migrations
	@echo "$(CYAN)Rolling back migrations...$(NC)"
	# Will be implemented in later stages
	@echo "$(YELLOW)Not implemented yet$(NC)"

db-seed: ## Seed database with test data
	@echo "$(CYAN)Seeding database...$(NC)"
	# Will be implemented in later stages
	@echo "$(YELLOW)Not implemented yet$(NC)"

# ==================== KAFKA ====================

kafka-topics: ## List Kafka topics
	docker exec -it kafka kafka-topics --list --bootstrap-server localhost:9092

kafka-consume-account: ## Consume account.created events
	docker exec -it kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic account.created --from-beginning

kafka-consume-ledger: ## Consume ledger.entry.appended events
	docker exec -it kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic ledger.entry.appended --from-beginning

# ==================== CLEANUP ====================

clean: ## Clean build artifacts
	@echo "$(CYAN)Cleaning...$(NC)"
	rm -rf coverage.out
	find . -name "*.test" -delete
	@echo "$(GREEN)✓ Cleaned$(NC)"

# ==================== DEPENDENCIES ====================

deps: ## Download dependencies
	@echo "$(CYAN)Downloading dependencies...$(NC)"
	go mod download
	@echo "$(GREEN)✓ Dependencies downloaded$(NC)"

deps-update: ## Update dependencies
	@echo "$(CYAN)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(NC)"

# ==================== BUILD ====================

build-all: ## Build all services
	@echo "$(CYAN)Building all services...$(NC)"
	cd services/account && go build -o ../../bin/account-service cmd/main.go
	cd services/transaction && go build -o ../../bin/transaction-service cmd/main.go
	cd services/ledger && go build -o ../../bin/ledger-service cmd/main.go
	cd services/balance-projection && go build -o ../../bin/balance-projection-service cmd/main.go
	@echo "$(GREEN)✓ All services built$(NC)"

# ==================== DOCKER ====================

docker-build: ## Build Docker images for all services
	@echo "$(CYAN)Building Docker images...$(NC)"
	# Will be implemented in later stages
	@echo "$(YELLOW)Not implemented yet$(NC)"

# ==================== MONITORING ====================

metrics: ## Open Prometheus UI
	@echo "$(CYAN)Opening Prometheus...$(NC)"
	xdg-open http://localhost:9090 2>/dev/null || open http://localhost:9090 2>/dev/null || echo "Open http://localhost:9090 in your browser"

traces: ## Open Jaeger UI
	@echo "$(CYAN)Opening Jaeger...$(NC)"
	xdg-open http://localhost:16686 2>/dev/null || open http://localhost:16686 2>/dev/null || echo "Open http://localhost:16686 in your browser"

grafana: ## Open Grafana UI
	@echo "$(CYAN)Opening Grafana...$(NC)"
	xdg-open http://localhost:3000 2>/dev/null || open http://localhost:3000 2>/dev/null || echo "Open http://localhost:3000 in your browser"
