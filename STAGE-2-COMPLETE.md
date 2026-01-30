# Stage 2: Account Service - Complete ✅

## What We Built

The **Account Service** is now fully implemented with:

### ✅ Domain Layer (Pure Business Logic)
- **Account Entity** (aggregate root)
- **Value Objects** (AccountNumber, Currency, AccountType, AccountStatus, Money)
- **Repository Interface** (port for persistence)
- **Event Publisher Interface** (port for events)
- **Domain Errors** (business rule violations)

### ✅ Application Layer (Use Cases)
- **CreateAccountUseCase** - Creates new accounts with validation
- **GetAccountUseCase** - Retrieves account by ID
- **GetAccountByNumberUseCase** - Retrieves account by account number

### ✅ Infrastructure Layer (External Dependencies)
- **PostgreSQL Repository** - CRUD operations with optimistic locking
- **Kafka Event Publisher** - Publishes domain events
- **Configuration** - Environment-based config

### ✅ API Layer (HTTP Interface)
- **HTTP Handlers** - REST endpoints
- **HTTP Server** - Middleware (logging, tracing, recovery)
- **DTOs** - Request/response structures

### ✅ Observability
- **OpenTelemetry Tracing** - Distributed tracing with Jaeger
- **Structured Logging** - Zap logger
- **Context Propagation** - Trace IDs across layers

### ✅ Testing
- **Unit Tests** - Domain logic validation

---

## Architecture Highlights

### Clean Architecture Layers
```
┌─────────────────────────────────────────────────────────────┐
│                      API Layer (HTTP)                        │
│                  Handlers, DTOs, Middleware                  │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                  Application Layer                           │
│              Use Cases (Business Workflows)                  │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                    Domain Layer                              │
│         Entities, Value Objects, Business Rules              │
│              (No external dependencies)                      │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                Infrastructure Layer                          │
│          Postgres, Kafka, Config (Adapters)                  │
└─────────────────────────────────────────────────────────────┘
```

### Key Design Patterns

1. **Hexagonal Architecture (Ports & Adapters)**
   - Domain defines interfaces (ports)
   - Infrastructure implements adapters
   - Domain is independent of infrastructure

2. **Dependency Inversion**
   - High-level modules don't depend on low-level modules
   - Both depend on abstractions (interfaces)

3. **Optimistic Locking**
   - Version field prevents concurrent modification conflicts
   - Database UPDATE checks version number

4. **Event Publishing**
   - Domain events published to Kafka
   - Other services can react to account creation
   - Enables event-driven architecture

---

## API Endpoints

### Create Account
```bash
POST /accounts
Content-Type: application/json

{
  "customer_id": "123e4567-e89b-12d3-a456-426614174000",
  "account_type": "CHECKING",
  "currency": "USD",
  "idempotency_key": "unique-request-id"
}

Response: 201 Created
{
  "account_id": "987fbc97-4bed-5078-9f07-9141ba07c9f3",
  "account_number": "ACC-1234567890",
  "customer_id": "123e4567-e89b-12d3-a456-426614174000",
  "account_type": "CHECKING",
  "currency": "USD",
  "status": "ACTIVE",
  "created_at": "2026-01-30T15:00:00Z"
}
```

### Get Account by ID
```bash
GET /accounts?id=987fbc97-4bed-5078-9f07-9141ba07c9f3

Response: 200 OK
{
  "account_id": "987fbc97-4bed-5078-9f07-9141ba07c9f3",
  "account_number": "ACC-1234567890",
  "customer_id": "123e4567-e89b-12d3-a456-426614174000",
  "account_type": "CHECKING",
  "currency": "USD",
  "status": "ACTIVE",
  "created_at": "2026-01-30T15:00:00Z",
  "updated_at": "2026-01-30T15:00:00Z",
  "version": 1
}
```

### Get Account by Number
```bash
GET /accounts/by-number?number=ACC-1234567890

Response: 200 OK
(same as above)
```

### Health Check
```bash
GET /health

Response: 200 OK
{
  "status": "healthy",
  "service": "account-service"
}
```

---

## Running the Service

### 1. Start Infrastructure
```bash
make infra-up
```

### 2. Run Account Service
```bash
cd services/account
go run cmd/main.go
```

Or use the Makefile:
```bash
make dev-account
```

### 3. Test the Service
```bash
# Create an account
curl -X POST http://localhost:8081/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "123e4567-e89b-12d3-a456-426614174000",
    "account_type": "CHECKING",
    "currency": "USD",
    "idempotency_key": "test-request-1"
  }'

# Get account
curl http://localhost:8081/accounts?id=<account_id>

# Health check
curl http://localhost:8081/health
```

### 4. View Events in Kafka
```bash
# List topics
make kafka-topics

# Consume account.created events
make kafka-consume-account
```

### 5. View Traces in Jaeger
```bash
# Open Jaeger UI
make traces
# Or visit: http://localhost:16686
```

---

## Testing

### Run Unit Tests
```bash
cd services/account
go test ./internal/domain/...
```

### Run All Tests
```bash
cd services/account
go test ./...
```

---

## What's Next?

In **Stage 3**, we'll build the **Transaction Service** which will:
- Handle debit/credit requests
- Validate transactions
- Orchestrate with Account Service
- Publish transaction events

---

## Key Learnings from Stage 2

### 1. **Clean Architecture Benefits**
- Domain logic is testable without infrastructure
- Easy to swap implementations (e.g., different database)
- Clear separation of concerns

### 2. **Event Publishing**
- Asynchronous communication between services
- Decouples services
- Enables event sourcing

### 3. **Optimistic Locking**
- Prevents lost updates in concurrent scenarios
- Version field tracks modifications
- Database enforces consistency

### 4. **Observability from Day One**
- Tracing helps debug distributed systems
- Structured logging provides context
- Metrics will be added in Stage 9

### 5. **Idempotency Key**
- Prevents duplicate account creation
- Client provides unique key
- Will be fully implemented in Stage 7

---

## Trade-offs Made

### ✅ Pros
- **Clean separation** of concerns
- **Testable** domain logic
- **Observable** with tracing
- **Event-driven** architecture ready

### ⚠️ Cons
- **More code** than a simple CRUD app
- **Learning curve** for clean architecture
- **Complexity** of distributed tracing

### 💡 Why It's Worth It
In banking systems, **correctness** and **auditability** are more important than simplicity. The extra structure pays off when:
- Debugging production issues
- Adding new features
- Ensuring regulatory compliance
- Scaling the system

---

**Ready for Stage 3? Confirm to continue!** 🚀
