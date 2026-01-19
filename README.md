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
