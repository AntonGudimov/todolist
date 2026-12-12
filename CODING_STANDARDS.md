# Coding Standards

Standards enforced during code review. Keep changes aligned with the existing service layout and test conventions.

## Architecture & Layering

- Each microservice lives in `services/<name>` and follows `cmd/` → `internal/transport/` → `internal/usecase/` → `internal/domain/`, with implementations in `internal/infrastructure/`.
- `internal/domain` defines entities and interfaces (`KeyStore`, `JWTService`, `UnitOfWork`) and never imports `usecase`, `transport`, or `infrastructure`.
- `internal/transport/http` handlers depend on `usecase` interfaces, never on concrete infrastructure types.
- Wire dependencies in `cmd/server/main.go` via constructors (`New<Service>`, `New<Handler>`).

## HTTP Transport

- Register versioned API routes under `/api/v1`; register service-level endpoints (`/health`, `/.well-known/jwks.json`) at the router root.
- Encode JSON fields in `camelCase` (`accessToken`).
- Map expected domain errors (`domain.Err*`) to 4xx responses; for unexpected errors, log with `logger.ErrorContext` and return `500` with `{"error": "Something went wrong"}`.

## Testing

- **HTTP transport tests** (`internal/transport/http/**`): mock the usecase service using `testify/mock` mocks from `internal/testutil/mocks/` and organize tests as a `testify/suite` with a fresh `gin.New()` router per test. Do not wire real infrastructure (e.g. `FileKeyStore`, Postgres) into handler tests.
- **Usecase tests** (`internal/usecase/**`): test business logic with fakes from `internal/testutil/fakes/`. Integration-style tests that exercise real keystore or JWT signing/verification belong here or in `internal/infrastructure/**`.
- **Repository tests** (`internal/infrastructure/postgres/**`): test against a disposable Postgres container via `testcontainers-go` in `TestMain`, running embedded migrations before executing the suite.
