# Go Boilerplate - Clean Architecture

Production-ready Golang boilerplate dengan Clean Architecture / Hexagonal pattern menggunakan Echo v4.

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

## Features

✅ Clean Architecture dengan dependency injection  
✅ PostgreSQL (SQLX) & Redis support  
✅ JWT Authentication dengan middleware  
✅ Password hashing dengan bcrypt  
✅ AES-256 encryption untuk sensitive data  
✅ OTP generation & verification  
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
✅ Utility functions (string, time, slug, crypto, otp)  
✅ Unit tests dengan coverage  
✅ Linting dengan golangci-lint  
✅ Security scanning dengan gosec  
✅ SonarQube integration untuk code quality  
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
│   ├── config/                     # Configuration
│   ├── database/                   # Database & transactions
│   ├── logger/                     # Structured logging
│   ├── validator/                  # Custom validators
│   ├── errors/                     # Custom error types
│   ├── jwt/                        # JWT authentication
│   ├── password/                   # Password hashing
│   ├── cache/                      # Redis cache helper
│   ├── queue/                      # Redis queue
│   ├── email/                      # Email sender
│   ├── storage/                    # File storage
│   ├── response/                   # Response helpers
│   ├── utils/                      # Utilities
│   ├── otp/                        # OTP generation
│   ├── crypto/                     # Encryption
│   └── slug/                       # URL slug
├── migrations/                     # SQL migrations
├── scripts/                        # Build & test scripts
└── docs/                           # Documentation
```

## Setup

1. **Clone repository:**
```bash
git clone <your-repo-url>
cd go-boilerplate
```

2. **Quick setup (automated):**
```bash
chmod +x scripts/setup.sh
./scripts/setup.sh
```

3. **Start services:**
```bash
docker-compose up -d
```

4. **Run migrations:**
```bash
make migrate-up
```

5. **Start application:**
```bash
make run
```

6. **Access Swagger UI:**
```
http://localhost:8080/swagger/index.html
```

For detailed setup instructions, see [Quick Start Guide](docs/QUICK_START.md).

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
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

Get User List:
```bash
curl http://localhost:8080/api/v1/users?page=1&limit=10
```

Get User by ID:
```bash
curl http://localhost:8080/api/v1/users/1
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

## Testing & Quality

```bash
# Generate mocks for testing
make mocks

# Run tests with coverage
make test

# Run linters
make lint

# Run security checks
make security-check

# Run SonarQube analysis
make sonar

# Run all quality checks
make mocks && make test && make lint && make security-check && make sonar
```

For detailed testing guide, see [Testing Guide](docs/TESTING.md).  
For SonarQube setup, see [SonarQube Guide](docs/SONARQUBE.md).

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

- [Quick Start Guide](docs/QUICK_START.md) ⭐
- [API Documentation](docs/API.md) 📡
- [Testing Guide](docs/TESTING.md) 🧪
- [SonarQube Integration](docs/SONARQUBE.md) 📊
- [Security Best Practices](docs/SECURITY.md) 🔒
- [Complete Features List](docs/FEATURES.md)
- [Error Handling Guide](docs/ERROR_HANDLING.md)
- [Authentication Guide](docs/AUTHENTICATION.md)
- [Monitoring & Observability](docs/MONITORING.md)
- [Production Features](docs/PRODUCTION_FEATURES.md)
- [Deployment Guide](docs/DEPLOYMENT.md)
- [Contributing Guide](CONTRIBUTING.md)
- [Changelog](CHANGELOG.md)

## Project Structure Highlights

- **Clean separation**: Domain → Usecase → Repository → Delivery
- **Interface-driven**: Easy mocking and testing
- **Middleware stack**: Auth, CORS, Rate Limit, Timeout, Security, Logging, Metrics
- **Helper packages**: JWT, Password, Cache, Queue, Email, Storage, Utils, Validator, OTP, Crypto, Slug
- **Production-ready**: Docker, CI/CD, Monitoring, Error handling, Security scanning

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- 📖 [Documentation](docs/)
- 🐛 [Issue Tracker](https://github.com/yourusername/go-boilerplate/issues)
- 💬 [Discussions](https://github.com/yourusername/go-boilerplate/discussions)
