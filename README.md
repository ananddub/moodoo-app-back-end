# Moodo Backend API

A mood tracking backend API built with Go and Fiber framework.

## Quick Start

1. Install dependencies:
```bash
go mod tidy
```

2. Copy and configure environment:
```bash
cp .env.example .env
```

3. Run with Docker:
```bash
make up
```

4. Or run locally (requires Postgres, Redis, Kafka, OpenFGA running):
```bash
make dev
```

5. Test the API:
```bash
curl http://localhost:4000/health
```

## API Documentation

### Scalar UI (interactive)
```
http://localhost:4000/scalar
```

### Generating Docs

```bash
# Generate Swagger 2.0 + OpenAPI 3.0
make openapi3

# Generate and run
make run
```

> Docs are auto-generated into `docs/` during Docker build.

## API Endpoints

All routes are prefixed with `/api/v1`.

### Auth — `/api/v1/auth`
| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth/signin` | Sign in |
| POST | `/auth/verify` | Verify OTP |
| POST | `/auth/refresh` | Refresh access token |
| POST | `/auth/logout` | Logout |
| GET | `/auth/whoami` | Get current user (auth required) |
| POST | `/auth/admin/signup` | Admin signup |
| POST | `/auth/admin/signin` | Admin signin |

### Profile — `/api/v1/profile`
| Method | Path | Description |
|--------|------|-------------|
| GET | `/profile` | Get profile |
| PATCH | `/profile` | Update profile |
| POST | `/profile/avatar/upload-url` | Get S3 upload URL |
| GET | `/profile/avatar` | Get avatar URL |
| POST | `/profile/avatar/confirm` | Confirm avatar upload |

### Workspaces — `/api/v1/workspaces`
| Method | Path | Description |
|--------|------|-------------|
| POST | `/workspaces` | Create workspace |
| GET | `/workspaces` | List my workspaces |
| GET | `/workspaces/:id` | Get workspace details |
| GET | `/workspaces/:id/members` | List members |
| POST | `/workspaces/:id/members` | Invite members |
| DELETE | `/workspaces/:id/members/:userId` | Remove member |
| GET | `/workspaces/invitations` | Get pending invitations |
| POST | `/workspaces/:id/invitations/accept` | Accept invitation |
| POST | `/workspaces/:id/invitations/reject` | Reject invitation |

### Mood — `/api/v1/workspaces/:id/mood`
| Method | Path | Description |
|--------|------|-------------|
| POST | `/workspaces/:id/mood` | Submit mood |
| GET | `/workspaces/:id/mood/me` | Get my mood history |
| GET | `/workspaces/:id/mood/analysis/weekly` | Weekly analysis |
| GET | `/workspaces/:id/mood/analysis/monthly` | Monthly analysis |

### Resources — `/api/v1/resources`
| Method | Path | Description |
|--------|------|-------------|
| POST | `/resources` | Create resource |
| GET | `/resources` | List resources (query: `workspace_id`) |
| GET | `/resources/:id` | Get resource |
| PATCH | `/resources/:id` | Update resource |
| DELETE | `/resources/:id` | Delete resource |

### Plans — `/api/v1/plans`
| Method | Path | Description |
|--------|------|-------------|
| POST | `/plans` | Create plan |
| GET | `/plans` | List plans |
| GET | `/plans/:id` | Get plan |
| PATCH | `/plans/:id` | Update plan |

### Subscriptions — `/api/v1/subscriptions`
| Method | Path | Description |
|--------|------|-------------|
| POST | `/subscriptions` | Create subscription |
| GET | `/subscriptions/me` | My subscriptions |
| GET | `/subscriptions/:id` | Get subscription |
| GET | `/subscriptions/:id/details` | Get with plan details |
| GET | `/subscriptions/:id/status` | Get status |
| GET | `/subscriptions/workspace/:workspace_id` | Active sub for workspace |
| POST | `/subscriptions/:id/cancel` | Cancel subscription |
| POST | `/subscriptions/:id/verify` | Verify payment |

## Project Structure

```
moodo-backend/
├── cmd/main.go                         # Entry point
├── internal/
│   ├── app/                            # Bootstrap, wiring, Fiber setup
│   ├── api/
│   │   ├── dto/                        # Shared response types
│   │   └── middleware/                 # Auth, rate limit, cache, FGA, subscription
│   ├── config/                         # Config loading
│   ├── features/
│   │   ├── auth/                       # Signup, signin, OTP, JWT
│   │   ├── users/                      # Profile, avatar
│   │   ├── workspace/                  # Workspaces, members, invitations
│   │   ├── mood/                       # Mood submission & analysis
│   │   ├── resource/                   # Resources
│   │   ├── plan/                       # Subscription plans
│   │   └── subscription/               # Razorpay subscriptions
│   ├── infrastructure/                 # Postgres, Redis, Kafka, OpenFGA, Email, Razorpay
│   ├── pkg/                            # JWT, logger, validation, S3, utils
│   └── template/                       # Email templates
├── gen/sqlc/                           # sqlc generated DB code
├── sql/
│   ├── migrations/                     # Goose migrations
│   └── query/                          # sqlc SQL queries
├── fga/                                # OpenFGA model
├── docs/                               # Generated Swagger/OpenAPI docs
├── configs/                            # Prometheus, Grafana config
└── job/                                # Kafka consumer / email worker
```

## Infrastructure

| Service | Purpose |
|---------|---------|
| TimescaleDB (Postgres) | Primary database |
| Redis | Caching, session storage |
| Redpanda (Kafka) | Async messaging (OTP emails) |
| OpenFGA | Fine-grained authorization |
| Razorpay | Subscription payments |
| S3-compatible | Avatar / file storage |

## Makefile Commands

```bash
make up              # Build and start app container
make dev             # Run locally without doc generation
make run             # Generate docs then run locally
make openapi3        # Generate Swagger + OpenAPI 3.0 docs
make generate        # Run sqlc code generation
make migrate-up      # Run DB migrations
make migrate-down    # Rollback last migration
make migrate-status  # Show migration status
make migrate-create  # Create new migration file
make test            # Run all tests
make build           # Build binary
```
