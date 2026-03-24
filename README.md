# Credit Decision and Management Service

Backend service in Go for client, bank, and credit management with concurrency, PostgreSQL persistence, Redis cache, domain events, and observability basics.

## Stack

- Go 1.24+
- REST API with `chi`
- PostgreSQL as primary database
- Redis for read caching
- Docker + Docker Compose
- Structured logging with `slog`
- Tests with `testing` and `testify`

## Project structure

- `cmd/api`: bootstrap and dependency wiring.
- `internal/domain`: domain entities and event names.
- `internal/handler`: HTTP handlers.
- `internal/service`: business logic and concurrent credit processing.
- `internal/repository`: PostgreSQL repositories and Redis cache decorator.
- `internal/events`: domain event publisher abstraction.
- `internal/middleware`: request logging and metrics middleware.
- `internal/observability`: Prometheus-style metrics endpoint.
- `migrations`: SQL migration files.

## Architectural decisions and trade-offs

### 1) Layered architecture with explicit boundaries

Decision:
- We separated responsibilities into `handler` (transport), `service` (business rules), `repository` (data access), and `domain` (core entities/constants).

Why:
- This keeps business logic independent from HTTP and storage details, making testing and future refactors safer.

### 2) PostgreSQL as source of truth + repository abstraction

Decision:
- PostgreSQL is the primary persistence layer. SQL lives in repository implementations behind interfaces.

Why:
- Predictable consistency and relational constraints fit the domain (`clients`, `banks`, `credits` with foreign keys and status/type checks).

Trade-off:
- Extra interface and wiring overhead, but it enables mocks/stubs in unit tests and future storage evolution.

### 3) Redis cache as a decorator, not as a core dependency

Decision:
- Redis is used as a cache decorator for frequent client reads (`CachedClientRepository`), while PostgreSQL remains authoritative.

Why:
- Improves read latency and reduces repeated DB fetches without changing service business code.

Trade-off:
- Cache invalidation and stale-read risks exist. We use a short TTL and write-through set on create, but this is still eventual consistency for cached reads.

### 4) Concurrency model in credit creation

Decision:
- Credit creation uses goroutines + channels with a small worker pool for parallel validations (client existence, bank existence, input checks).

Why:
- Demonstrates concurrent processing explicitly and keeps validation path efficient under load.

### 5) Event-driven shape via interface-based publisher

Decision:
- Domain events (`CreditCreated`, `CreditApproved`) are emitted through a `Publisher` interface with a log-based implementation.

Why:
- Keeps the service ready for Kafka/NATS/Redis Streams integration without changing business logic.

Trade-off:
- Current implementation is not durable messaging; it is intentionally lightweight for this exercise.

### 6) Observability-first baseline

Decision:
- Added structured logs (`slog`), health endpoint (`/health`), metrics endpoint (`/metrics`), and pprof server.

Why:
- Production readiness depends on being able to inspect health, throughput, and hotspots quickly.

Trade-off:
- Basic custom metrics are intentionally simple and not as complete as full OpenTelemetry/Prometheus instrumentation.

### 7) Testing strategy (fast feedback + realistic path)

Decision:
- Unit tests cover core business logic and validation paths with fakes/stubs.
- Integration test is opt-in via `TEST_POSTGRES_DSN` for real PostgreSQL interaction.

Why:
- Balances fast local feedback with realistic DB verification.

Trade-off:
- Integration coverage is narrower by default because it is environment-dependent and not always run locally.

### 8) Dockerized runtime and CI guardrails

Decision:
- Dockerfile + compose for reproducible runtime.
- CI pipeline runs format checks, vet, tests, and build.

Why:
- Reduces setup friction and enforces minimum quality gates on every change.

Trade-off:
- CI is intentionally lean; advanced checks (race detector, security scans, contract tests) are possible next steps.

## Run with Docker

```bash
docker compose up --build
```

Services:

- API: `http://localhost:8080`
- pprof: `http://localhost:6060/debug/pprof`
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`

## Run locally

1. Start dependencies:

```bash
docker compose up -d db redis
```

2. Apply migration:

```bash
psql postgres://postgres:postgres@localhost:5432/creditdb -f migrations/000001_create_clients.up.sql
```

3. Run API:

```bash
go run ./cmd/api
```

Environment variables:

- `POSTGRES_DSN` (default `postgres://postgres:postgres@localhost:5432/creditdb?sslmode=disable`)
- `REDIS_ADDR` (default `localhost:6379`)
- `HTTP_ADDR` (default `:8080`)
- `PPROF_ADDR` (default `:6060`)

## Endpoints

- `GET /health`
- `GET /metrics`
- `POST /clients`
- `GET /clients/{id}`
- `POST /banks`
- `GET /banks/{id}`
- `POST /credits`
- `GET /credits/{id}`
- `POST /credits/evaluate`

## Testing and benchmarks

Run all tests:

```bash
go test ./...
```

Run benchmark:

```bash
go test ./internal/service -bench=. -run ^$
```

Run integration test with real DB:

```bash
TEST_POSTGRES_DSN=postgres://postgres:postgres@localhost:5432/creditdb?sslmode=disable go test ./internal/repository -run Integration
```

## Performance and profiling report

Latest benchmark and pprof results are documented in:

- `docs/performance_report.md`

## AI usage disclosure

AI-assisted support was used for refactoring assistance, test scaffolding, and documentation drafting.
Architecture decisions, implementation trade-offs, and final validations were reviewed and curated by the repository author.
