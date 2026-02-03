# Moodo Backend API

A mood tracking backend API built with Go and Fiber framework.

## Quick Start

1. Install dependencies:
```bash
go mod tidy
```

2. Run the server:
```bash
go run cmd/main.go
```

3. Test the API:
```bash
curl http://localhost:8080/health
```

## API Documentation

The Moodo API provides comprehensive documentation through multiple interfaces:

### 📚 Available Documentation Endpoints

- **Scalar UI (OpenAPI 3.0)**: `http://localhost:4000/reference` - Modern, interactive API documentation with OpenAPI 3.0
- **Swagger UI (Legacy)**: `http://localhost:4000/swagger/index.html` - Traditional Swagger 2.0 interface  
- **OpenAPI 3.0 Spec**: `http://localhost:4000/openapi.json` - Raw OpenAPI 3.0 specification
- **Swagger 2.0 Spec**: `http://localhost:4000/swagger.json` - Raw Swagger 2.0 specification

### 🚀 Recommended Interface

We recommend using **Scalar UI** at `/reference` for the best experience. It provides:
- Modern, clean interface with OpenAPI 3.0 support
- Built-in API testing capabilities
- Better user experience than traditional Swagger UI
- Interactive playground

### 🛠 Generating Documentation

```bash
# Generate OpenAPI 3.0 docs (recommended)
make openapi3

# Generate Swagger 2.0 docs only
make swagger

# Generate docs and run server
make docs-dev
```

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Authentication
- `POST /api/v1/auth/signup` - User signup
- `POST /api/v1/auth/signin` - User signin  
- `POST /api/v1/auth/verify` - Verify OTP

### Mood
- `POST /api/v1/mood/submit` - Submit daily mood
- `GET /api/v1/mood/history` - Get mood history

### Dashboard
- `GET /api/v1/dashboard` - Get dashboard data

## Project Structure

```
moodo/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration
│   ├── domain/                 # Domain entities
│   ├── usecase/               # Business logic
│   ├── repository/            # Data access
│   ├── delivery/              # HTTP handlers
│   ├── middleware/            # Middleware
│   └── infrastructure/        # External services
├── migrations/                # Database migrations
├── configs/                   # Configuration files
└── go.mod                     # Go modules
```

## Architecture UML Diagram

The following diagram illustrates the clean architecture and feature-based structure of the Moodo backend:

```mermaid
classDiagram
    direction TB
    
    %% HTTP Layer
    class FiberApp {
        +Listen(addr string)
        +Use(middleware)
        +Group(prefix string)
    }
    
    %% ============ AUTH FEATURE ============
    class AuthHandler {
        -service AuthService
        +SignUp(c *fiber.Ctx) error
        +SignIn(c *fiber.Ctx) error
        +Verify(c *fiber.Ctx) error
        +RefreshToken(c *fiber.Ctx) error
        +Logout(c *fiber.Ctx) error
    }
    
    class AuthService {
        -repo AuthRepository
        -redis RedisClient
        -kafka KafkaProducer
        +SignUp(ctx, req) Response
        +SignIn(ctx, req) Response
        +Verify(ctx, otp) Response
        +RefreshToken(ctx, token) Response
        +Logout(ctx, userID) error
    }
    
    class AuthRepository {
        <<interface>>
        +CreateUser(ctx, params) User
        +GetUserByEmail(ctx, email) User
        +GetUserByID(ctx, id) User
        +StoreRefreshToken(ctx, params) error
        +DeleteRefreshToken(ctx, token) error
    }
    
    %% ============ MOOD FEATURE ============
    class MoodHandler {
        -service MoodService
        +SubmitMood(c *fiber.Ctx) error
        +GetMoodHistory(c *fiber.Ctx) error
        +GetWeeklyAnalysis(c *fiber.Ctx) error
        +GetMonthlyAnalysis(c *fiber.Ctx) error
    }
    
    class MoodService {
        -repo MoodRepository
        +SubmitMood(ctx, userID, wsID, x, y) Response
        +GetMyMoodHistory(ctx, userID, wsID, limit) []Response
        +GetWeeklyAnalysis(ctx, wsID) Analysis
        +GetMonthlyAnalysis(ctx, wsID) Analysis
    }
    
    class MoodRepository {
        <<interface>>
        +CreateUserMood(ctx, memberID, x, y) UserMood
        +GetUserMoodHistory(ctx, memberID, limit) []MoodRow
        +GetWorkspaceMemberID(ctx, wsID, userID) UUID
        +GetMoodWithXandY(ctx, x, y) Mood
        +GetWorkspaceMoodAggregates(ctx, wsID, start, end) Aggregates
    }
    
    %% ============ WORKSPACE FEATURE ============
    class WorkspaceHandler {
        -service WorkspaceService
        +CreateWorkspace(c *fiber.Ctx) error
        +GetWorkspace(c *fiber.Ctx) error
        +ListWorkspaces(c *fiber.Ctx) error
        +AddMember(c *fiber.Ctx) error
    }
    
    class WorkspaceService {
        -repo WorkspaceRepository
        +CreateWorkspace(ctx, userID, name) Response
        +GetWorkspace(ctx, id) Response
        +ListUserWorkspaces(ctx, userID) []Response
        +AddMember(ctx, wsID, userID) error
    }
    
    class WorkspaceRepository {
        <<interface>>
        +CreateWorkspace(ctx, params) Workspace
        +GetWorkspaceByID(ctx, id) Workspace
        +ListUserWorkspaces(ctx, userID) []Workspace
        +AddMember(ctx, wsID, userID) error
    }
    
    %% ============ INFRASTRUCTURE ============
    class PostgresDB {
        +Connect() *pgxpool.Pool
        +Queries *sqlc.Queries
    }
    
    class RedisClient {
        +Set(ctx, key, value, ttl) error
        +Get(ctx, key) string
        +Delete(ctx, key) error
    }
    
    class KafkaProducer {
        +Produce(topic, message) error
    }
    
    class EmailService {
        +SendOTP(email, otp) error
    }
    
    %% ============ MIDDLEWARE ============
    class AuthMiddleware {
        +ValidateJWT(c *fiber.Ctx) error
    }
    
    class RateLimitMiddleware {
        +Limit(c *fiber.Ctx) error
    }
    
    %% ============ RELATIONSHIPS ============
    
    %% Fiber routes to handlers
    FiberApp --> AuthHandler : routes
    FiberApp --> MoodHandler : routes
    FiberApp --> WorkspaceHandler : routes
    FiberApp --> AuthMiddleware : uses
    FiberApp --> RateLimitMiddleware : uses
    
    %% Handler to Service (Dependency Injection)
    AuthHandler --> AuthService : depends on
    MoodHandler --> MoodService : depends on
    WorkspaceHandler --> WorkspaceService : depends on
    
    %% Service to Repository (Interface)
    AuthService --> AuthRepository : uses
    MoodService --> MoodRepository : uses
    WorkspaceService --> WorkspaceRepository : uses
    
    %% Service to Infrastructure
    AuthService --> RedisClient : uses
    AuthService --> KafkaProducer : uses
    
    %% Repository to Database
    AuthRepository --> PostgresDB : queries
    MoodRepository --> PostgresDB : queries
    WorkspaceRepository --> PostgresDB : queries
    
    %% Kafka to Email
    KafkaProducer ..> EmailService : async triggers
```

### Layer Description

| Layer | Description |
|-------|-------------|
| **Delivery (HTTP)** | Fiber handlers that process HTTP requests and responses |
| **Service** | Business logic layer containing use cases |
| **Repository** | Data access layer with interface abstractions |
| **Infrastructure** | External services (PostgreSQL, Redis, Kafka, Email) |
| **Middleware** | Cross-cutting concerns (Auth, Rate Limiting) |
