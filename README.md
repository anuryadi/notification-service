# Go Boilerplate - Clean Architecture

Production-ready Golang boilerplate dengan Clean Architecture / Hexagonal pattern menggunakan Echo v4.

## Features

✅ Clean Architecture dengan dependency injection  
✅ PostgreSQL (SQLX) & Redis support  
✅ JWT Authentication dengan middleware  
✅ Password hashing dengan bcrypt  
✅ Structured logging dengan Zap (trace ID per request)  
✅ Request validation dengan custom validators  
✅ Standardized API response (success, error, pagination)  
✅ Swagger documentation (development only)  
✅ Graceful shutdown  
✅ Health check endpoint  
✅ Prometheus metrics endpoint  
✅ Context propagation untuk timeout & cancellation  
✅ Custom error handling dengan proper HTTP status codes  
✅ Rate limiting per IP  
✅ Security headers (XSS, HSTS, CSP, etc)  
✅ CORS configuration  
✅ Request timeout middleware  
✅ Redis caching helper  
✅ Redis queue system  
✅ Database transaction helper  
✅ Email sender (SMTP)  
✅ File upload with validation  
✅ Local storage helper  
✅ Pagination helper  
✅ Utility functions (string, time)  
✅ Unit tests dengan coverage  
✅ Linting dengan golangci-lint  
✅ Docker & Docker Compose support  
✅ GitHub Actions CI/CD  
✅ Database migration scripts  
✅ EditorConfig untuk konsistensi code style  

## Struktur Project

```
.
├── cmd/
│   └── api/
│       └── main.go                 # Entry point aplikasi
├── internal/
│   ├── domain/                     # Entities & Interfaces
│   │   ├── user.go
│   │   └── pagination.go
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/            # HTTP handlers
│   │       ├── middleware/         # Custom middlewares
│   │       ├── dto/                # Request/Response DTOs
│   │       └── route/              # Route definitions
│   ├── usecase/                    # Business logic
│   └── repository/                 # Data access layer
├── pkg/                            # Reusable packages
│   ├── config/
│   ├── database/
│   ├── logger/
│   ├── validator/
│   ├── errors/                     # Custom error types
│   └── cache/                      # Redis cache helper
├── migrations/                     # SQL migrations
├── scripts/                        # Build & test scripts
└── docs/                           # Documentation
```

## Setup

1. Copy environment file:
```bash
cp .env.example .env
```

2. Install dependencies:
```bash
go mod download
```

3. Jalankan PostgreSQL dan Redis (via Docker):
```bash
docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=boilerplate_db postgres:15
docker run -d -p 6379:6379 redis:7
```

4. Jalankan migrasi database:
```bash
psql -h localhost -U postgres -d boilerplate_db -f migrations/001_create_users_table.up.sql
```

5. Generate Swagger docs:
```bash
make swagger
```

6. Jalankan aplikasi:
```bash
make run
```

## API Endpoints

- `GET /health` - Health check (DB + Redis status)
- `GET /metrics` - Prometheus metrics
- `GET /swagger/*` - Swagger UI (development only)
- `POST /api/v1/users` - Create user
- `GET /api/v1/users?page=1&limit=10` - Get user list with pagination
- `GET /api/v1/users/:id` - Get user by ID

## Error Handling

Boilerplate ini menggunakan centralized error handling dengan custom error types:

- `404 Not Found` - Resource tidak ditemukan
- `400 Bad Request` - Request tidak valid atau validation error
- `409 Conflict` - Resource sudah ada (duplicate)
- `401 Unauthorized` - Authentication error
- `403 Forbidden` - Authorization error
- `500 Internal Server Error` - Server error

Semua error response mengikuti format standar:
```json
{
  "meta": {
    "success": false,
    "message": "Error message",
    "code": 404
  },
  "errors": null
}
```

Lihat [ERROR_HANDLING.md](docs/ERROR_HANDLING.md) untuk detail lengkap.

## Contoh Request

Create User:
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'
```

Get User List:
```bash
curl http://localhost:8080/api/v1/users?page=1&limit=10
```

Get User by ID:
```bash
curl http://localhost:8080/api/v1/users/1
```

## Testing & Quality

```bash
# Run tests with coverage
make test

# Run linters
make lint

# Run both
make test && make lint
```

## Docker Deployment

```bash
# Start all services (app, postgres, redis)
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

## Documentation

- [Complete Features List](docs/FEATURES.md)
- [Error Handling Guide](docs/ERROR_HANDLING.md)
- [Authentication Guide](docs/AUTHENTICATION.md)
- [Monitoring & Observability](docs/MONITORING.md)
- [Production Features](docs/PRODUCTION_FEATURES.md)
- [Deployment Guide](docs/DEPLOYMENT.md)

## Project Structure Highlights

- **Clean separation**: Domain → Usecase → Repository → Delivery
- **Interface-driven**: Easy mocking and testing
- **Middleware stack**: Auth, CORS, Rate Limit, Timeout, Security, Logging, Metrics
- **Helper packages**: JWT, Password, Cache, Queue, Email, Storage, Utils, Validator
- **Production-ready**: Docker, CI/CD, Monitoring, Error handling

## Response Format

Success:
```json
{
  "meta": {
    "success": true,
    "message": "User created successfully",
    "code": 201
  },
  "data": {...}
}
```

Paginated:
```json
{
  "meta": {
    "success": true,
    "message": "Users retrieved successfully",
    "code": 200
  },
  "data": [...],
  "pagination": {
    "current_page": 1,
    "next_page": 2,
    "prev_page": 0,
    "total_pages": 5,
    "total_data": 50,
    "limit": 10
  }
}
```

Error:
```json
{
  "meta": {
    "success": false,
    "message": "Validation failed",
    "code": 400
  },
  "errors": {...}
}
```
