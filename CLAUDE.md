# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Graph Tools — code-review-graph + graphify

**HARD RULE: This project has TWO knowledge graphs. Use them for 100% of
code exploration. Manual search (Grep / Glob / Read-for-exploration / find
/ rg / fd) is FORBIDDEN BY DEFAULT and only allowed when the user
explicitly authorizes it ("just grep it", "use find", etc.).**

The graphs are faster, cheaper (fewer tokens), and give structural context
(callers, dependents, communities, test coverage) that flat file search
cannot. When unsure which graph to use, fire BOTH in parallel (one message,
multiple tool calls) — code-review-graph for precise edges, graphify for
orientation and community structure.

### code-review-graph (MCP — call directly)

| Tool | Use when |
|------|----------|
| `semantic_search_nodes` | Finding functions/classes by name or keyword |
| `query_graph` | callers_of, callees_of, imports_of, tests_for |
| `get_minimal_context` | Token-efficient context for review |
| `detect_changes` | Risk-scored change analysis |
| `get_impact_radius` | Blast radius of a change |
| `get_affected_flows` | Which execution paths are impacted |
| `get_review_context` | Source snippets for review |
| `get_architecture_overview` | High-level codebase structure |
| `refactor_tool` | Planning renames, finding dead code |

### graphify (CLI — run via Bash from project root)

| Command | Use when |
|---------|----------|
| `graphify query "..."` | BFS traversal answer for a question |
| `graphify explain "X"` | Single node + neighbors with edge types/confidence |
| `graphify path "A" "B"` | Shortest path between two nodes |
| read `graphify-out/GRAPH_REPORT.md` | God nodes, communities, orientation |

### Auto-update workflow

- code-review-graph: PostToolUse hook fires after every Edit/Write/Bash → graph updates automatically.
- graphify: git post-commit/post-checkout hooks rebuild on commit/branch switch. After heavy in-session edits, run `graphify update .` to refresh sooner.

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

## graphify

This project has a graphify knowledge graph at graphify-out/.

Rules:
- Before answering architecture or codebase questions, read graphify-out/GRAPH_REPORT.md for god nodes and community structure
- If graphify-out/wiki/index.md exists, navigate it instead of reading raw files
- For cross-module "how does X relate to Y" questions, prefer `graphify query "<question>"`, `graphify path "<A>" "<B>"`, or `graphify explain "<concept>"` over grep — these traverse the graph's EXTRACTED + INFERRED edges instead of scanning files
- After modifying code files in this session, run `graphify update .` to keep the graph current (AST-only, no API cost)
