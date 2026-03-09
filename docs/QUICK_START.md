# Quick Start Guide

## Prerequisites

- Go 1.21 or higher
- Docker & Docker Compose
- PostgreSQL client (for migrations)

## Installation

### Option 1: Automated Setup (Recommended)

```bash
# Clone repository
git clone <your-repo-url>
cd go-boilerplate

# Run setup script
chmod +x scripts/setup.sh
./scripts/setup.sh

# Start services
docker-compose up -d

# Run migrations
make migrate-up

# Start application
make run
```

### Option 2: Manual Setup

```bash
# 1. Clone repository
git clone <your-repo-url>
cd go-boilerplate

# 2. Copy environment file
cp .env.example .env

# 3. Install dependencies
go mod download

# 4. Install tools
go install github.com/swaggo/swag/cmd/swag@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 5. Generate Swagger docs
make swagger

# 6. Start PostgreSQL and Redis
docker-compose up -d postgres redis

# 7. Run migrations
make migrate-up

# 8. Start application
make run
```

## Verify Installation

### 1. Check Health

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "meta": {
    "success": true,
    "message": "Health check",
    "code": 200
  },
  "data": {
    "postgres": "ok",
    "redis": "ok"
  }
}
```

### 2. Access Swagger UI

Open browser: http://localhost:8080/swagger/index.html

### 3. Create a User

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

### 4. Get Users List

```bash
curl http://localhost:8080/api/v1/users?page=1&limit=10
```

### 5. Check Metrics

```bash
curl http://localhost:8080/metrics
```

## Development Workflow

### Running Tests

```bash
# Run all tests
make test

# Run specific test
go test -v ./internal/usecase/...
```

### Running Linters

```bash
make lint
```

### Creating Migrations

```bash
make migrate-create
# Enter migration name when prompted
```

### Viewing Logs

```bash
# Docker logs
make docker-logs

# Application logs (when running locally)
# Logs are output to stdout in JSON format
```

## Common Tasks

### Add New Endpoint

1. Define domain interface in `internal/domain/`
2. Implement repository in `internal/repository/`
3. Implement usecase in `internal/usecase/`
4. Create handler in `internal/delivery/http/handler/`
5. Add route in `internal/delivery/http/route/route.go`
6. Add Swagger comments
7. Regenerate docs: `make swagger`

### Add Authentication to Route

```go
// In route.go
protected := v1.Group("")
protected.Use(custommw.JWTAuth(jwtManager))
{
    protected.GET("/profile", userHandler.GetProfile)
}
```

### Use Database Transaction

```go
import "github.com/anuryadi/go-boilerplate/pkg/database"

err := database.WithTransaction(ctx, db, func(tx *sqlx.Tx) error {
    // Your transactional operations
    return nil
})
```

### Send Email

```go
import "github.com/anuryadi/go-boilerplate/pkg/email"

emailSender := email.NewEmailSender(emailConfig)
err := emailSender.Send(
    []string{"user@example.com"},
    "Welcome",
    "Welcome to our app!",
)
```

### Cache Data

```go
import "github.com/anuryadi/go-boilerplate/pkg/cache"

cache := cache.NewRedisCache(redisClient)

// Set
cache.Set(ctx, "key", data, 5*time.Minute)

// Get
var result MyType
cache.Get(ctx, "key", &result)
```

## Troubleshooting

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Database Connection Failed

- Check if PostgreSQL is running: `docker ps`
- Verify credentials in `.env`
- Check database exists: `psql -h localhost -U postgres -l`

### Redis Connection Failed

- Check if Redis is running: `docker ps`
- Test connection: `redis-cli ping`

### Swagger Not Loading

- Regenerate docs: `make swagger`
- Check `APP_ENV=development` in `.env`
- Restart application

## Next Steps

- Read [Authentication Guide](AUTHENTICATION.md)
- Read [Error Handling Guide](ERROR_HANDLING.md)
- Read [Monitoring Guide](MONITORING.md)
- Explore example code in `internal/`
- Check [Complete Features List](FEATURES.md)
