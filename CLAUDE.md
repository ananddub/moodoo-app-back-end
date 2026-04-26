# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## MCP Tools: code-review-graph

**IMPORTANT: This project has a knowledge graph. ALWAYS use the
code-review-graph MCP tools BEFORE using Grep/Glob/Read to explore
the codebase.** The graph is faster, cheaper (fewer tokens), and gives
you structural context (callers, dependents, test coverage) that file
scanning cannot.

### When to use graph tools FIRST

- **Exploring code**: `semantic_search_nodes` or `query_graph` instead of Grep
- **Understanding impact**: `get_impact_radius` instead of manually tracing imports
- **Code review**: `detect_changes` + `get_review_context` instead of reading entire files
- **Finding relationships**: `query_graph` with callers_of/callees_of/imports_of/tests_for
- **Architecture questions**: `get_architecture_overview` + `list_communities`

Fall back to Grep/Glob/Read **only** when the graph doesn't cover what you need.

### Key Tools

| Tool | Use when |
|------|----------|
| `detect_changes` | Reviewing code changes — gives risk-scored analysis |
| `get_review_context` | Need source snippets for review — token-efficient |
| `get_impact_radius` | Understanding blast radius of a change |
| `get_affected_flows` | Finding which execution paths are impacted |
| `query_graph` | Tracing callers, callees, imports, tests, dependencies |
| `semantic_search_nodes` | Finding functions/classes by name or keyword |
| `get_architecture_overview` | Understanding high-level codebase structure |
| `refactor_tool` | Planning renames, finding dead code |

### Workflow

1. The graph auto-updates on file changes (via hooks).
2. Use `detect_changes` for code review.
3. Use `get_affected_flows` to understand impact.
4. Use `query_graph` pattern="tests_for" to check coverage.

---

## Commands

```bash
make dev             # Run server without doc regeneration (fast)
make run             # Regenerate Swagger docs then run
make build           # Compile binary to ./moodo

make test            # Clear test cache + run all tests (go test ./... -v)
make clean_cache_test # Clear Go test cache only

make migrate-up      # Apply pending Goose migrations
make migrate-down    # Rollback last migration
make migrate-status  # Show migration state
make migrate-create  # Prompt for name, create new migration file

make generate        # Regenerate gen/sqlc/ from sql/query/*.sql
make swagger         # Regenerate Swagger 2.0 docs
make openapi3        # Regenerate Swagger 2.0 + convert to OpenAPI 3.0

make docker-up       # Start all docker-compose services
make up              # Build & start only the app container
make pgcli           # Connect to DB via pgcli
```

Run a single test package:
```bash
go test ./internal/features/auth/... -v
```

## Architecture

**Entry point**: `cmd/main.go` calls `Bootstrap` (initializes all infra clients into a `Dependencies` struct), then `Wire` (constructs handlers and registers all routes under `/api/v1`).

### Feature structure

Each domain lives under `internal/features/<name>/` with three fixed sub-packages:

```
delivery/http/   — handler.go (Fiber handlers) + routes.go (route registration) + handler_test.go
service/         — business logic, calls repository
repository/      — sqlc queries + any raw DB calls
dto/             — request/response structs with validate:"" tags
```

Current features: `auth`, `users`, `workspace`, `mood`, `resource`, `plan`, `subscription`.

### Shared API layer (`internal/api/`)

- `dto/response.go` — generic `Response[T]` wrapper used by every endpoint
- `middleware/auth.go` — JWT `Protected` middleware; sets `user_id` in `c.Locals`
- `middleware/fga.go` — `FgaCheck` reads `user_id` from locals, checks OpenFGA tuple for workspace/resource access
- `middleware/cache.go` — Redis response cache for GET requests; key pattern supports `{user_id}`, `{id}`, `{workspaceId}` placeholders
- `middleware/invalidate.go` — cache invalidation companion for mutating requests
- `middleware/subscription.go` — `RequireActiveSubscription` blocks workspace routes when subscription is expired/missing
- `middleware/ratelimit.go` — per-IP rate limiting via Redis

### Infrastructure (`internal/infrastructure/`)

Thin connection wrappers instantiated once in `Bootstrap` and injected everywhere: PostgreSQL (pgxpool), Redis, Kafka/Redpanda (Sarama), OpenFGA, email (SMTP), Razorpay.

### Background jobs (`job/`)

`job/main.go:SetupQueue` is launched as a goroutine in `Bootstrap`. It consumes the `otp-notifications` Kafka topic and dispatches OTP emails via SMTP.

### Database

- sqlc generates `gen/sqlc/` from `sql/query/*.sql` — never edit `gen/sqlc/` directly; run `make generate` after changing queries.
- Migrations live in `sql/migrations/` (Goose).
- `internal/pkg/errors/sql/` maps pgx error codes to typed HTTP errors.

### Error handling

`internal/pkg/errors/errs/` provides typed constructors (`NewBadRequestError`, `NewUnauthorizedError`, etc.) that return `HTTPError` with a snake-case `Code` string, HTTP status, optional `FieldError` slice for validation, and an `Override` flag. All middleware errors go through `sendMiddlewareError`.

### FGA authorization

UUIDs are stored in OpenFGA tuples **without dashes** (hex-no-dashes format). `normalizeUUID` in `middleware/fga.go` strips dashes before every check. Model definition is in `fga/model.json`.

## Testing

Tests are integration-first using testcontainers-go. `internal/testing/containers/container.go` spins up real containers for PostgreSQL, Redis, Redpanda, OpenFGA, and MinIO (reused across runs via `WithReuseByName`). Goose migrations run automatically at container startup so tests always have an up-to-date schema.

Each feature's `handler_test.go` builds a full Fiber app wired to real containers and drives it with `net/http/httptest` requests via `fiber.App.Test()`.

## API Docs

After `make run` or `make openapi3`:
- Scalar UI: `http://localhost:4000/scalar`
- Swagger JSON: `http://localhost:4000/swagger/doc.json`
