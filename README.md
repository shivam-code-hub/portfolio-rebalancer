# Portfolio Rebalancer

A backend service for managing user portfolios and keeping them aligned with target allocations. When market movements shift a user's portfolio away from their original allocation, the rebalancer calculates the exact buy/sell transactions needed to restore it — either synchronously for immediate results, or asynchronously via a durable message queue for high-throughput scenarios.

---

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)
- [API Reference](#api-reference)
- [Rebalancing Logic](#rebalancing-logic)
- [Async Flow and Fault Tolerance](#async-flow-and-fault-tolerance)
- [Running Tests](#running-tests)
- [Design Decisions](#design-decisions)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                        HTTP Layer                           │
│        Gin Router  ·  JWT Middleware  ·  Controllers        │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                     Service Layer                           │
│    AuthService  ·  PortfolioService  ·  RebalanceService    │
└──────────┬──────────────────────────────────────┬───────────┘
           │                                      │
┌──────────▼──────────────┐          ┌────────────▼────────────┐
│    Repository Layer     │          │      Queue Layer        │
│  UserRepo               │          │  NATS Publisher         │
│  PortfolioRepo          │          │  Rebalance Worker       │
│  RebalanceRepo          │          └────────────┬────────────┘
└──────────┬──────────────┘                       │
           │                                      │
┌──────────▼──────────────┐          ┌────────────▼────────────┐
│      PostgreSQL          │          │    NATS JetStream       │
└─────────────────────────┘          └─────────────────────────┘
```

The system supports two rebalancing modes:

- **Sync** (`POST /rebalance`) — calculates and saves transactions inline, returns them immediately in the response.
- **Async** (`POST /rebalance/async`) — publishes a job to NATS JetStream and returns a `request_id` immediately. A background worker processes the job with automatic retries and idempotency protection.

---

## Tech Stack

| Concern | Choice | Reason |
|---|---|---|
| Language | Go 1.23 | Typed, fast, excellent concurrency primitives |
| Web framework | Gin | Minimal overhead, good middleware support |
| Database | PostgreSQL 16 | ACID guarantees, JSONB for flexible allocation storage |
| Messaging | NATS JetStream | Durable consumers, at-least-once delivery, low operational overhead |
| Auth | JWT HS256 | Stateless, standard, no session store needed |
| Migrations | golang-migrate | Version-controlled, rollback-capable schema changes |

---

## Project Structure

```
portfolio-rebalancer/
├── cmd/api/
│   └── main.go                    # Wiring: server, router, graceful shutdown
├── internal/
│   ├── auth/                      # JWT generation & validation, bcrypt hashing
│   ├── config/
│   │   ├── config.go              # Env-based configuration with validation
│   │   ├── migrate.go             # Migration runner
│   │   └── migrations/            # SQL migration files (up + down)
│   ├── controller/                # HTTP handlers — decode, delegate, encode
│   ├── dto/                       # Request/response shapes, separate from models
│   ├── errs/                      # Typed sentinel errors used across all layers
│   ├── middleware/                 # JWT authentication middleware
│   ├── model/                     # Domain models: User, Portfolio, RebalanceTransaction
│   ├── queue/
│   │   ├── nats_client.go         # NATS JetStream connection & stream setup
│   │   ├── rebalance_publisher.go # Publishes RebalanceRequestedEvent
│   │   └── rebalance_worker.go    # Background consumer with retry & idempotency
│   ├── repository/                # All DB access — raw SQL via pgx, no ORM
│   ├── response/                  # Uniform JSON response helpers
│   └── service/                   # Business logic — rebalancing algorithm lives here
└── test/mocks/                    # Testify mocks generated from interfaces
```

---

## Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- Go 1.23+ (only needed if running outside Docker)

### 1. Clone and configure

```bash
git clone <your-repo-url>
cd portfolio-rebalancer
cp .env.example .env
```

Open `.env` and set a strong `JWT_SECRET` (minimum 16 characters). Everything else has a working default for local development.

### 2. Start everything with Docker

```bash
docker compose up --build
```

This starts PostgreSQL, NATS JetStream, and the API server. Database migrations run automatically on startup.

The API is available at `http://localhost:8080`.

### 3. Verify the service is up

```bash
curl http://localhost:8080/health
# {"message":"service is healthy"}
```

### Running locally without Docker

```bash
# Start only the backing services
docker compose up postgres nats -d

# Run the server
go run cmd/api/main.go
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `8080` | HTTP listen port |
| `POSTGRES_HOST` | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_USER` | `postgres` | Database user |
| `POSTGRES_PASSWORD` | `postgres` | Database password |
| `POSTGRES_DB` | `portfolio_rebalancer` | Database name |
| `JWT_SECRET` | *(required)* | Token signing secret — minimum 16 characters |
| `JWT_ACCESS_TOKEN_TTL_MINUTES` | `60` | Token lifetime in minutes |
| `NATS_URL` | `nats://localhost:4222` | NATS server connection URL |
| `NATS_STREAM_NAME` | `REBALANCE_EVENTS` | JetStream stream name |
| `NATS_REBALANCE_SUBJECT` | `portfolio.rebalance.requested` | Subject for rebalance events |
| `NATS_REBALANCE_CONSUMER` | `rebalance-worker` | Durable consumer group name |
| `NATS_STREAM_REPLICAS` | `1` | Replica count — `1` for local, `3` for a production cluster |
| `ENABLE_ASYNC_REBALANCE` | `true` | Set `false` to disable NATS entirely and run sync-only |

---

## API Reference

All portfolio and rebalance endpoints require a `Authorization: Bearer <token>` header. Obtain a token via signup or login.

### Auth

#### `POST /auth/signup` — Create account

```bash
curl -X POST http://localhost:8080/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email": "alice@example.com", "password": "password123"}'
```

```json
{
  "access_token": "<jwt>",
  "user_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "email": "alice@example.com"
}
```

#### `POST /auth/login` — Get token

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "alice@example.com", "password": "password123"}'
```

---

### Portfolio

#### `POST /portfolio` — Create portfolio

Allocation values must be percentages that sum to exactly 100.

```bash
curl -X POST http://localhost:8080/portfolio \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "allocation": {"stocks": 60, "bonds": 30, "gold": 10}
  }'
```

**`201 Created`**
```json
{
  "id": "...",
  "user_id": "d290f1ee-...",
  "allocation": {"bonds": 30, "gold": 10, "stocks": 60},
  "created_at": "2025-04-07T10:00:00Z",
  "updated_at": "2025-04-07T10:00:00Z"
}
```

#### `GET /portfolio/:userId` — Get portfolio

```bash
curl http://localhost:8080/portfolio/d290f1ee-... \
  -H "Authorization: Bearer <token>"
```

---

### Rebalancing

#### `POST /rebalance` — Synchronous rebalance

Pass in the user's current (post-market) allocation. The service computes and persists the transactions needed to restore the original allocation and returns them in the response body.

```bash
curl -X POST http://localhost:8080/rebalance \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "d290f1ee-...",
    "new_allocation": {"stocks": 70, "bonds": 20, "gold": 10}
  }'
```

**`200 OK`**
```json
{
  "transactions": [
    {
      "id": "...",
      "user_id": "d290f1ee-...",
      "request_id": "a1b2c3d4-...",
      "action": "SELL",
      "asset": "stocks",
      "rebalance_percent": 10,
      "created_at": "2025-04-07T10:01:00Z"
    },
    {
      "id": "...",
      "user_id": "d290f1ee-...",
      "request_id": "a1b2c3d4-...",
      "action": "BUY",
      "asset": "bonds",
      "rebalance_percent": 10,
      "created_at": "2025-04-07T10:01:00Z"
    }
  ]
}
```

#### `POST /rebalance/async` — Asynchronous rebalance

Enqueues a rebalance job and returns immediately. The job is processed in the background.

```bash
curl -X POST http://localhost:8080/rebalance/async \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "d290f1ee-...",
    "new_allocation": {"stocks": 70, "bonds": 20, "gold": 10}
  }'
```

**`202 Accepted`**
```json
{
  "request_id": "a1b2c3d4-...",
  "status": "PENDING"
}
```

#### `GET /jobs/:requestId` — Poll job status

```bash
curl http://localhost:8080/jobs/a1b2c3d4-... \
  -H "Authorization: Bearer <token>"
```

**`200 OK`**
```json
{
  "request_id": "a1b2c3d4-...",
  "user_id": "d290f1ee-...",
  "status": "COMPLETED",
  "created_at": "2025-04-07T10:01:00Z",
  "updated_at": "2025-04-07T10:01:05Z"
}
```

Possible status values: `PENDING` → `PROCESSING` → `COMPLETED` or `FAILED`

#### `GET /rebalance/:userId/transactions` — Transaction history

Returns all rebalance transactions for a user, most recent first.

```bash
curl http://localhost:8080/rebalance/d290f1ee-.../transactions \
  -H "Authorization: Bearer <token>"
```

---

## Rebalancing Logic

The core algorithm is in `internal/service/rebalance_service.go` (`calculateRebalanceTransactions`).

**The key insight:** The portfolio's *original* allocation (stored at creation time) is the *target*. The `new_allocation` in a rebalance request represents the *current state* after market movement. The algorithm computes the delta for each asset and generates the minimum set of transactions to restore the target.

**Example walkthrough**

Original allocation stored at portfolio creation:
```json
{"stocks": 60, "bonds": 30, "gold": 10}
```

New allocation reported after market movement:
```json
{"stocks": 70, "bonds": 20, "gold": 10}
```

| Asset | Target | Current | Delta | Transaction |
|---|---|---|---|---|
| stocks | 60% | 70% | −10% | **SELL 10%** |
| bonds | 30% | 20% | +10% | **BUY 10%** |
| gold | 10% | 10% | 0% | *(none)* |

**Edge cases handled**

- Allocation values must be non-negative and sum to exactly 100 (tolerance ±0.0001 to handle float rounding).
- Assets present in the target but missing from the current allocation are treated as 0% — generating a BUY.
- Assets in the current allocation that do not exist in the original target generate a SELL for their full percentage.
- Deltas within the tolerance threshold (±0.0001) produce no transaction.

---

## Async Flow and Fault Tolerance

```
Client              API Server              NATS JetStream        Worker
  │                     │                        │                   │
  │  POST /rebalance/async                        │                   │
  │────────────────────►│                        │                   │
  │                     │  1. Create Job (PENDING)│                   │
  │                     │  2. Create Snapshot     │                   │
  │                     │  3. Publish event ──────►                   │
  │  202 { request_id } │                        │                   │
  │◄────────────────────│                        │  4. Fetch message │
  │                     │                        │◄──────────────────│
  │                     │                        │                   │  5. Check job status
  │                     │                        │                   │  6. Mark PROCESSING
  │                     │                        │                   │  7. Calculate txns
  │                     │                        │                   │  8. Save txns
  │                     │                        │  9. Ack           │
  │                     │                        │◄──────────────────│
  │                     │                        │                   │  10. Mark COMPLETED
```

**Fault tolerance mechanisms**

- **Durable consumer** — JetStream persists messages to disk. If the worker crashes mid-processing, the message is redelivered automatically on restart.
- **Idempotency** — Before processing, the worker reads the job's current status. If it is no longer `PENDING` (already processed, failed, or a duplicate delivery), the message is acknowledged and skipped without re-running any logic.
- **Automatic retry with back-off** — On a retriable error the worker calls `NakWithDelay(2s)` to requeue the message after a short delay. Up to 5 delivery attempts are made before the message is terminated and the job is marked `FAILED`.
- **Publisher failure safety** — If publishing to NATS fails after the job record is created, the job is immediately updated to `FAILED` so it does not remain stuck in `PENDING` indefinitely.
- **Configurable replicas** — `NATS_STREAM_REPLICAS` defaults to `1` for local development. Set it to `3` in a production NATS cluster for stream-level redundancy.

---

## Running Tests

```bash
# All tests
go test ./...

# With verbose output
go test -v ./...

# A specific layer
go test ./internal/service/...
go test ./internal/controller/...
go test ./internal/repository/...
```

Tests are unit tests using mocked dependencies at every layer boundary:

| Layer | Mocks | File |
|---|---|---|
| Controller | Service interfaces | `internal/controller/*_test.go` |
| Service | Repository + Queue interfaces | `internal/service/*_test.go` |
| Repository | `DBTX` interface | `internal/repository/*_test.go` |

---

## Design Decisions

**PostgreSQL over Elasticsearch**
The assignment permitted any database. PostgreSQL was chosen because the data model is inherently relational — users own portfolios which have transactions, with referential integrity enforced at the database level. ACID transactions are important on the rebalance write path (snapshot + job + transactions must either all succeed or all be rolled back). `JSONB` handles the open-ended allocation map efficiently while still allowing Postgres operators to query into it.

**NATS JetStream over Kafka**
NATS JetStream provides at-least-once delivery and durable consumers with a dramatically smaller operational footprint — a single binary, no ZooKeeper, no separate broker cluster. For a service of this scale it is the right fit, and the assignment explicitly allowed alternatives to Kafka.

**Two rebalance endpoints (sync and async)**
The assignment described the rebalance API as a third-party provider that could send updates at high volume. The async endpoint is the answer to that requirement — it decouples the HTTP request from the computation, lets the system absorb bursts, and handles retries without blocking the caller. The sync endpoint stays for the simple case and for testing.

**`model` and `dto` packages kept separate**
Domain models reflect the database schema. DTOs are the API contract. Keeping them separate means the two can evolve independently — a new internal field on a model does not leak into the API response, and an API change does not necessarily require a migration.

**Raw SQL via pgx, no ORM**
For a system where the query set is bounded and well-defined, raw SQL gives full visibility and control. There is no hidden N+1, no magic reflection, and query plans are exactly what they look like.

**Allocation stored as JSONB**
Asset classes are open-ended and user-defined. A JSONB column keeps the schema flexible without requiring a migration every time a new asset class appears. The trade-off is that cross-user aggregate queries on allocations require JSONB operators, which is acceptable given the read patterns here.