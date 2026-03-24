# Requirements Checklist (Non-bonus scope)

Source: `Prueba Tecnica Backend - Go` (excluding Block D bonus).

## General and base technical requirements

- Go 1.22+: met (`go 1.24.0`).
- REST API: met (`chi` router).
- PostgreSQL primary persistence: met (`clients`, `banks`, `credits` repositories + migrations).
- Redis usage (cache/rate-limit/locks): met (Redis cache decorator for client reads).
- Docker + Docker Compose: met (`Dockerfile` + compose with API, Postgres, Redis).
- Contexts, goroutines, channels: met (`CreateCredit` uses timeout context + worker pool over channels).
- English code/docs/comments: met (README + code in English).

## Block 0 (mandatory)

- Structured project layout (`cmd`, `internal`, `migrations`): met.
- Functional APIs for Clients/Banks/Credits: met.
- Proper error handling: met (HTTP status mapping + service validation errors).
- Structured logging: met (`slog` middleware + startup logs).
- PostgreSQL migrations and decoupled repositories: met.

## Block A (Concurrency & Performance)

- Explicit goroutines/channels/worker pool: met in `CreditService.CreateCredit`.
- Concurrent credit processing and validations: met.
- Performance awareness via benchmarks: met (`BenchmarkCreateCredit`).
- pprof profiling: met (`profiles/cpu.out`, `profiles/mem.out`, report in `docs/performance_report.md`).
- Redis caching: met.

## Block B (Distributed architecture)

- Event-driven domain events (`CreditCreated`, `CreditApproved`): met via publisher interface and log implementation.
- Clear boundaries (handlers/services/domain/infrastructure): met.
- Observability:
  - structured logging: met
  - basic metrics endpoint: met (`/metrics`)
  - healthcheck endpoint: met (`/health`)

## Block C (Testing & CI/CD)

- Unit tests for business logic: met (`internal/service/*_test.go`).
- Integration test with real DB (opt-in): met (`internal/repository/postgres_client_repository_integration_test.go`).
- Mocks/stubs usage: met (fake repos/publisher in unit tests).
- CI pipeline lint/test/build: met (`.github/workflows/ci.yml`).
- CI process explained in README: met.
