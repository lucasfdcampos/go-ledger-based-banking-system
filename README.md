# Bank-Grade Ledger-Based Banking System

A production-ready, event-sourced banking system built with Go, demonstrating enterprise-grade patterns used in real financial institutions.

## 🏦 System Overview

This system implements a **ledger-based banking architecture** where:
- **No balance columns exist** in the database
- All balances are **derived from immutable ledger entries**
- **Event sourcing** provides complete audit trails
- **CQRS** separates write and read models
- **Microservices** ensure independent scalability and deployment

## 🏗️ Architecture Principles

### 1. **Append-Only Ledger**
Every financial transaction is recorded as an immutable entry. Balance is calculated by summing all entries for an account.

**Why?**
- Regulatory compliance (SOX, PCI-DSS)
- Complete audit trail
- Temporal queries ("What was the balance on Dec 31?")
- Dispute resolution

### 2. **Event Sourcing**
State changes are stored as events, not current state.

**Why?**
- Event replay for debugging
- Rebuild projections from scratch
- Time-travel queries
- Business intelligence

### 3. **CQRS (Command Query Responsibility Segregation)**
- **Write side**: Commands → Postgres (source of truth)
- **Read side**: Projections → Redis (optimized queries)

**Why?**
- Independent scaling of reads and writes
- Optimized data models for each use case
- Eventual consistency where acceptable

### 4. **Microservices**
Each service owns its bounded context.

**Why?**
- Independent deployment
- Technology flexibility
- Failure isolation
- Team autonomy

## 📊 Services

| Service | Responsibility | Port |
|---------|---------------|------|
| **Account Service** | Account lifecycle management | 8081 |
| **Transaction Service** | Transaction validation and orchestration | 8082 |
| **Ledger Service** | Immutable ledger entries | 8083 |
| **Balance Projection** | Real-time balance calculation from events | 8084 |

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **Event Bus**: Apache Kafka
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Tracing**: Jaeger (OpenTelemetry)
- **Metrics**: Prometheus
- **Dashboards**: Grafana
- **Logs**: Loki
- **Serialization**: Protocol Buffers

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.21+
- Make

### 1. Start Infrastructure
```bash
make infra-up
```

This starts:
- Kafka + Zookeeper
- PostgreSQL
- Redis
- Jaeger
- Prometheus
- Grafana
- Loki

### 2. Verify Services
```bash
# Check Kafka topics
make kafka-topics

# View infrastructure logs
make infra-logs
```

### 3. Access UIs
- **Kafka UI**: http://localhost:8080
- **Jaeger**: http://localhost:16686
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)

### 4. Generate Protobuf Code
```bash
make proto-gen
```

## 📁 Project Structure

```
.
├── docker-compose.yml          # Infrastructure definition
├── Makefile                    # Development commands
├── proto/                      # Protobuf event schemas
│   ├── events/
│   │   ├── account.proto
│   │   ├── transaction.proto
│   │   └── ledger.proto
│   └── buf.yaml
├── pkg/                        # Shared libraries
│   ├── kafka/                  # Kafka producer/consumer
│   ├── postgres/               # Database client
│   ├── redis/                  # Redis client
│   ├── observability/          # Tracing, metrics, logging
│   └── errors/                 # Error handling
├── services/
│   ├── account/                # Account service
│   ├── transaction/            # Transaction service
│   ├── ledger/                 # Ledger service
│   └── balance-projection/     # Balance projection service
└── scripts/
    ├── init-kafka-topics.sh    # Kafka topic creation
    └── init-postgres.sql       # Database schema
```

## 🗄️ Database Schema

### Accounts Table
```sql
CREATE TABLE accounts (
    id UUID PRIMARY KEY,
    account_number VARCHAR(20) UNIQUE NOT NULL,
    customer_id UUID NOT NULL,
    account_type VARCHAR(20) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    version INT NOT NULL
);
```

### Ledger Entries Table (Append-Only)
```sql
CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL,
    transaction_id UUID NOT NULL,
    entry_type VARCHAR(10) NOT NULL, -- DEBIT, CREDIT
    amount DECIMAL(19, 4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    balance_after DECIMAL(19, 4),
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL
);

-- Triggers prevent UPDATE/DELETE operations
```

### Transactions Table
```sql
CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    from_account_id UUID,
    to_account_id UUID,
    amount DECIMAL(19, 4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL
);
```

## 📨 Kafka Topics

| Topic | Partitions | Retention | Purpose |
|-------|-----------|-----------|---------|
| `account.created` | 3 | 7 days | Account creation events |
| `transaction.requested` | 5 | 7 days | Transaction initiation |
| `transaction.completed` | 5 | 7 days | Successful transactions |
| `transaction.failed` | 5 | 7 days | Failed transactions |
| `ledger.entry.appended` | 5 | 7 days | Ledger entries (keyed by account_id) |
| `balance.updated` | 5 | Compacted | Balance projections |
| `dlq.*` | 3 | 30 days | Dead letter queues |

## 🔍 Observability

### Tracing (Jaeger)
Every request is traced end-to-end using OpenTelemetry:
- Trace ID propagation via context
- Span creation for each operation
- Distributed tracing across services

### Metrics (Prometheus)
Key metrics exposed:
- Request latency (p50, p95, p99)
- Error rates
- Kafka consumer lag
- Database connection pool stats
- Cache hit/miss ratios

### Logs (Loki)
Structured logging with:
- Correlation IDs
- Trace IDs
- Request context

## 🧪 Testing Strategy

```bash
# Unit tests
make test

# Integration tests
make test-integration

# Coverage report
make test-coverage
```

## 🔧 Development Commands

```bash
# Show all available commands
make help

# Start infrastructure
make infra-up

# Stop infrastructure
make infra-down

# Generate Protobuf code
make proto-gen

# Run linters
make lint

# Format code
make fmt

# Build all services
make build-all

# View Kafka topics
make kafka-topics

# Consume events
make kafka-consume-account
make kafka-consume-ledger
```

## 🎯 Design Decisions & Trade-offs

### Why No Balance Column?
**Decision**: Calculate balance from ledger entries
**Trade-off**: 
- ✅ Complete audit trail
- ✅ Regulatory compliance
- ✅ Temporal queries
- ❌ Slower balance queries (mitigated by Redis projections)

### Why Event Sourcing?
**Decision**: Store events, not state
**Trade-off**:
- ✅ Full history
- ✅ Event replay
- ✅ Debugging
- ❌ Complexity
- ❌ Storage overhead

### Why CQRS?
**Decision**: Separate read and write models
**Trade-off**:
- ✅ Optimized for each use case
- ✅ Independent scaling
- ❌ Eventual consistency
- ❌ Complexity

### Why Microservices?
**Decision**: Service per bounded context
**Trade-off**:
- ✅ Independent deployment
- ✅ Failure isolation
- ✅ Technology flexibility
- ❌ Distributed system complexity
- ❌ Network overhead

## 📚 Banking Terminology

- **Ledger**: Append-only record of all financial transactions
- **Projection**: Derived view of data (e.g., current balance)
- **Idempotency**: Same request produces same result
- **Settlement**: Final transfer of funds
- **Reconciliation**: Verification that ledger matches projections
- **Double-Entry Bookkeeping**: Every debit has a corresponding credit

## 🔐 Security Considerations

- **mTLS**: Service-to-service encryption (Stage 13)
- **Secrets Management**: Vault integration (Stage 13)
- **Authentication**: JWT-based auth (Stage 13)
- **Authorization**: RBAC (Stage 13)
- **Audit Logging**: All operations logged

## 📈 Stages

This project is built incrementally:

1. ✅ **Stage 1**: Architecture, domain modeling, infrastructure
2. **Stage 2**: Account service
3. **Stage 3**: Transaction service
4. **Stage 4**: Ledger service
5. **Stage 5**: Balance projection service
6. **Stage 6**: Redis caching strategy
7. **Stage 7**: Idempotency patterns
8. **Stage 8**: Retry, DLQ, poison messages
9. **Stage 9**: Observability
10. **Stage 10**: Contract testing
11. **Stage 11**: Load testing (k6)
12. **Stage 12**: Failure scenarios
13. **Stage 13**: Security (mTLS, auth)
14. **Stage 14**: Production readiness

## 📖 Study Resources

Before implementing each stage, study:

### Stage 1 (Current)
- Event Sourcing patterns
- CQRS architecture
- Kafka fundamentals
- PostgreSQL transaction isolation
- OpenTelemetry concepts

### Recommended Reading
- "Designing Data-Intensive Applications" - Martin Kleppmann
- "Building Microservices" - Sam Newman
- "Domain-Driven Design" - Eric Evans
- "Enterprise Integration Patterns" - Gregor Hohpe

## 🤝 Contributing

This is an educational project. Contributions welcome!

## 📄 License

MIT License

---

**Built with ❤️ for learning bank-grade system design**
