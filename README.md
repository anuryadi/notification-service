# Go Boilerplate - Clean Architecture

Production-ready Golang boilerplate dengan Clean Architecture / Hexagonal pattern menggunakan Echo v4.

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
│   └── validator/
└── migrations/                     # SQL migrations
```

## Fitur

- Clean Architecture dengan dependency injection
- PostgreSQL (SQLX) & Redis support
- Structured logging dengan Zap (trace ID per request)
- Request validation dengan go-playground/validator
- Standardized API response (success, error, pagination)
- Swagger documentation (development only)
- Graceful shutdown
- Health check endpoint
- Context propagation untuk timeout & cancellation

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

- `GET /health` - Health check
- `GET /swagger/*` - Swagger UI (development only)
- `POST /api/v1/users` - Create user
- `GET /api/v1/users?page=1&limit=10` - Get user list with pagination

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
