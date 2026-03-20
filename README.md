# Senior Backend Engineer: Notification Service

> **Mendemonstrasikan arsitektur backend production-ready, pola reliability, dan operational excellence**

## 🎯 Ringkasan

Proyek ini menunjukkan kemampuan senior-level backend engineering melalui implementasi **Notification Service** yang komprehensif. Dibangun sebagai demonstrasi teknis dengan penekanan pada pemikiran arsitektural, kesiapan produksi, dan operational excellence.

### 🏗️ Yang Didemonstrasikan

- **Arsitektur Sistem**: Platform notifikasi multi-channel dengan provider failover
- **Reliability Engineering**: Circuit breakers, retry logic, dead letter queues
- **Optimisasi Performance**: Priority queues, worker pools, intelligent caching
- **Production Readiness**: Monitoring komprehensif, structured logging, graceful degradation
- **Kualitas Kode**: Clean architecture, proper error handling, strategi testing ekstensif

## 🚀 Fitur Utama

### Pengiriman Multi-Channel
- **Email, SMS, Push** dengan abstraksi provider yang bersih
- **Automatic failover** antara provider primer dan sekunder  
- **Provider health monitoring** dengan circuit breaker protection
- **Batch processing** untuk efisiensi tinggi

### Reliability & Performance
- **Circuit breakers** untuk fault tolerance provider
- **Exponential backoff retry** dengan klasifikasi error yang cerdas
- **Priority-based message queues** dengan backend Redis
- **Worker pools** menggunakan Go channels dan goroutines

### REST API Lengkap
- **Send notifications** (single dan batch)
- **Delivery status tracking** dengan detailed attempt history
- **Message retry** untuk failed notifications
- **Statistics dan analytics** dengan time range filtering
- **Webhook endpoints** untuk provider callbacks

### Operational Excellence
- **Prometheus metrics** untuk monitoring komprehensif
- **Structured logging** dengan correlation IDs
- **Health checks** untuk integrasi load balancer
- **Graceful shutdown** dengan proper resource cleanup

## 🏛️ Arsitektur

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   REST API      │    │  Message Queue   │    │ Provider Gateway│
│                 │───▶│                  │───▶│                 │
│ • Authentication│    │ • Priority Queues│    │ • Circuit Breaker│
│ • Rate Limiting │    │ • Retry Logic    │    │ • Failover Logic │
│ • Validation    │    │ • Dead Letter Q  │    │ • Health Checks  │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │     Redis        │    │ External APIs   │
│                 │    │                  │    │                 │
│ • Partitioned   │    │ • Caching        │    │ • SendGrid/SES  │
│ • Indexed       │    │ • Rate Limiting  │    │ • Twilio        │
│ • Migrations    │    │ • Session Store  │    │ • FCM           │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

## 🛠️ Implementasi Teknis

### Komponen Inti

#### 1. **Provider Gateway** (`internal/provider/`)
```go
// Provider manager dengan failover otomatis
type ProviderManager struct {
    providers        map[string]domain.Provider
    channelProviders map[domain.NotificationChannel][]string
    logger          *zap.Logger
}

// Base provider dengan circuit breaker dan metrics
func (bp *BaseProvider) ExecuteWithResilience(
    ctx context.Context,
    operation func() (*domain.ProviderResponse, error),
) (*domain.ProviderResponse, error)
```

#### 2. **Multi-Channel Support** (`internal/provider/`)
```go
// Email Provider - SendGrid/SES integration
type EmailProvider struct {
    *provider.BaseProvider
    config EmailConfig
    client HTTPClient
}

// SMS Provider - Twilio integration  
type SMSProvider struct {
    *provider.BaseProvider
    config SMSConfig
    client HTTPClient
}

// Push Provider - FCM integration
type PushProvider struct {
    *provider.BaseProvider
    config PushConfig
    client HTTPClient
}
```

#### 3. **REST API Layer** (`internal/delivery/http/`)
```go
// Notification handlers dengan validasi lengkap
func (nh *NotificationHandler) SendNotification(c echo.Context) error
func (nh *NotificationHandler) GetDeliveryStatus(c echo.Context) error
func (nh *NotificationHandler) RetryMessage(c echo.Context) error
func (nh *NotificationHandler) BatchSendNotifications(c echo.Context) error
```

#### 4. **Business Logic** (`internal/usecase/`)
```go
// Notification usecase dengan queue integration
func (nu *NotificationUsecase) SendNotification(
    ctx context.Context, 
    request *SendNotificationRequest,
) (*SendNotificationResponse, error)
```

### Desain Database

**Tabel terpartisi** untuk performa skala besar:
```sql
-- Messages dipartisi berdasarkan created_at untuk performa time-series
CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    external_id VARCHAR(255) UNIQUE NOT NULL,
    channel notification_channel NOT NULL,
    status delivery_status NOT NULL DEFAULT 'pending',
    -- ... field lainnya
) PARTITION BY RANGE (created_at);

-- Index yang dioptimasi untuk pola query umum
CREATE INDEX idx_messages_priority_created 
    ON messages(priority, created_at) 
    WHERE status IN ('pending', 'queued');
```

### Manajemen Konfigurasi

**Konfigurasi berbasis environment** dengan default yang masuk akal:
```go
type NotificationConfig struct {
    Queue         QueueConfig         // Pengaturan worker pool
    Cache         CacheConfig         // Konfigurasi TTL Redis  
    RateLimit     RateLimitConfig     // Limit per-user/provider
    CircuitBreaker CircuitBreakerConfig // Threshold kegagalan
    Providers     ProvidersConfig     // Provider primer/sekunder
}
```

## 📊 Monitoring & Observability

### Prometheus Metrics
- **Queue metrics**: Depth, processing time, throughput
- **Circuit breaker**: State changes, failure rates, recovery time
- **Worker pool**: Utilization, processing duration, error rates
- **Provider health**: Response times, success rates, failover events

### Structured Logging
```go
logger.Info("Message berhasil diproses",
    zap.String("message_id", message.ID),
    zap.String("provider_id", provider.ID),
    zap.Duration("processing_time", duration),
    zap.String("correlation_id", correlationID),
)
```

## 🚀 Cara Menjalankan

### Prerequisites
- Go 1.23+
- PostgreSQL 13+
- Redis 6+
- Docker & Docker Compose (optional)

### Setup Database
```bash
# Jalankan migrasi database
make migrate-up

# Atau manual
psql -d notification_db -f migrations/001_create_users_table.up.sql
psql -d notification_db -f migrations/002_create_notification_tables.up.sql
```

### Environment Variables
```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=notification_db
DB_USER=postgres
DB_PASSWORD=password

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# Provider Configurations
SENDGRID_API_KEY=your_sendgrid_key
TWILIO_ACCOUNT_SID=your_twilio_sid
TWILIO_AUTH_TOKEN=your_twilio_token
FCM_SERVER_KEY=your_fcm_key
```

### Menjalankan Aplikasi
```bash
# Development
make run

# Atau langsung
go run cmd/api/main.go

# Production build
make build
./bin/api
```

### Testing API
```bash
# Health check
curl http://localhost:8080/health

# Send notification
curl -X POST http://localhost:8080/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "email",
    "recipient": {
      "id": "test-user",
      "address": "test@example.com"
    },
    "content": {
      "subject": "Test Notification",
      "html": "<h1>Hello World!</h1>"
    }
  }'
```

## 🚀 API Endpoints

### Core Notification APIs

#### Send Notification
```http
POST /api/v1/notifications
Content-Type: application/json

{
  "external_id": "order-123",
  "channel": "email",
  "recipient": {
    "id": "user-456",
    "address": "user@example.com",
    "name": "John Doe"
  },
  "content": {
    "subject": "Order Confirmation",
    "html": "<h1>Thank you for your order!</h1>",
    "text": "Thank you for your order!"
  },
  "priority": "high",
  "scheduled_at": "2024-01-15T10:00:00Z"
}
```

#### Get Delivery Status
```http
GET /api/v1/notifications/{message_id}/status

Response:
{
  "message_id": "msg-789",
  "status": "delivered",
  "channel": "email",
  "recipient": {...},
  "delivery_attempts": [...]
}
```

#### Batch Send
```http
POST /api/v1/notifications/batch
{
  "notifications": [
    {...notification1...},
    {...notification2...}
  ]
}
```

#### Message Statistics
```http
GET /api/v1/notifications/stats?from=2024-01-01T00:00:00Z&to=2024-01-31T23:59:59Z

Response:
{
  "stats": {
    "total": 10000,
    "delivered": 9500,
    "failed": 300,
    "pending": 200
  }
}
```

### Provider Management

#### Provider Health Check
```http
GET /api/v1/notifications/providers/health

Response:
{
  "status": "healthy",
  "providers": {
    "sendgrid-email": "healthy",
    "twilio-sms": "degraded",
    "fcm-push": "healthy"
  }
}
```

#### Webhook Endpoints
```http
POST /api/v1/notifications/webhook/{provider_id}
```

## 🚦 Status Implementasi

### ✅ Fase 1-4: Foundation & Provider Gateway (SELESAI)
- ✅ **Domain Models** - Clean architecture dengan DDD patterns
- ✅ **Database Schema** - Partitioned tables dengan optimized indexes
- ✅ **Circuit Breakers** - Production-ready fault tolerance
- ✅ **Retry Logic** - Exponential backoff dengan dead letter queues
- ✅ **Message Queues** - Priority-based Redis queues dengan worker pools
- ✅ **Provider Gateway** - Multi-provider failover dengan health monitoring
- ✅ **Email Provider** - SendGrid/SES integration dengan attachment support
- ✅ **SMS Provider** - Twilio integration dengan international validation
- ✅ **Push Provider** - FCM integration dengan platform-specific configs

### ✅ Fase 8: API Layer (SELESAI)
- ✅ **REST Endpoints** - Comprehensive API dengan proper validation
- ✅ **Repository Layer** - Database operations dengan error handling
- ✅ **Business Logic** - Usecase layer dengan queue integration
- ✅ **Request/Response DTOs** - Type-safe models dengan validation tags
- ✅ **Batch Processing** - Multi-notification support dengan individual tracking
- ✅ **Webhook Handling** - Provider callback integration
- ✅ **Statistics API** - Message analytics dan reporting

### 🔄 Fase Selanjutnya (Dalam Perencanaan)
- 🔄 **Template Engine** - Go template integration dengan versioning
- 🔄 **Rate Limiting** - Per-user/provider/API rate controls
- 🔄 **Security Layer** - JWT scopes dan PII masking
- 🔄 **Monitoring** - Extended Prometheus metrics dan alerting
- 🔄 **Performance Testing** - Load testing dan optimization

## 📁 Struktur Proyek

```
├── internal/
│   ├── domain/           # Domain models dan interfaces
│   │   ├── notification.go
│   │   └── provider.go
│   ├── provider/         # Provider gateway dan implementasi
│   │   ├── base_provider.go
│   │   ├── manager.go
│   │   ├── email/
│   │   │   └── email_provider.go
│   │   ├── sms/
│   │   │   └── sms_provider.go
│   │   └── push/
│   │       └── push_provider.go
│   ├── queue/            # Message queue dan worker pools
│   │   ├── message_queue.go
│   │   └── worker_pool.go
│   ├── repository/       # Data access layer
│   │   └── notification_repository.go
│   ├── usecase/          # Business logic
│   │   └── notification_usecase.go
│   └── delivery/         # HTTP handlers dan DTOs
│       └── http/
│           ├── handler/
│           │   └── notification_handler.go
│           └── dto/
│               └── notification_dto.go
├── pkg/
│   ├── circuitbreaker/   # Implementasi circuit breaker
│   ├── retry/            # Retry logic dengan backoff
│   ├── errors/           # Error handling dan klasifikasi
│   ├── cache/            # Manajemen Redis key
│   └── config/           # Manajemen konfigurasi
├── migrations/           # Migrasi schema database
└── .kiro/specs/         # Spesifikasi teknis
    └── notification-service/
        ├── requirements.md
        ├── design.md
        └── tasks.md
```

## 🎯 Highlight Senior Engineering

### Pemikiran Arsitektural
- **Domain-Driven Design** dengan bounded contexts yang jelas
- **Clean Architecture** dengan dependency inversion
- **Provider Gateway Pattern** dengan automatic failover
- **Event-driven architecture** dengan async processing

### Pengalaman Produksi
- **Operational concerns** built-in dari hari pertama
- **Monitoring dan alerting** dengan metrics yang actionable
- **Multi-provider resilience** dengan circuit breaker protection
- **Comprehensive error handling** dengan proper classification

### Kualitas Kode
- **Interface-driven design** untuk testability dan fleksibilitas
- **Type-safe implementations** dengan proper validation
- **Structured logging** dengan correlation dan context
- **Production-ready patterns** dengan graceful degradation

## 🎓 Learning Outcomes

Proyek ini mendemonstrasikan keahlian dalam:

1. **System Design** - Merancang sistem yang scalable dan reliable
2. **Go Programming** - Pola advanced, concurrency, interfaces  
3. **API Design** - RESTful APIs dengan proper validation dan error handling
4. **Provider Integration** - Multi-channel notification dengan failover
5. **Database Design** - Optimisasi performance, partitioning, indexing
6. **Reliability Engineering** - Circuit breakers, retries, monitoring
7. **Production Operations** - Deployment, monitoring, troubleshooting

## 🔧 Stack Teknologi

- **Bahasa**: Go 1.23+ (memanfaatkan proyek yang ada)
- **Database**: PostgreSQL dengan partitioning dan indexing
- **Cache**: Redis untuk queuing, rate limiting, dan caching
- **Monitoring**: Prometheus metrics dengan Grafana dashboards
- **Logging**: Structured logging dengan Zap
- **Testing**: Property-based testing dengan coverage komprehensif

## 📈 Pertimbangan Skalabilitas

### Horizontal Scaling
- **Stateless services** untuk horizontal scaling yang mudah
- **Queue-based processing** untuk distribusi load
- **Database partitioning** untuk distribusi data
- **Provider abstraction** untuk deployment multi-region

### Optimisasi Performance
- **Connection pooling** untuk efisiensi resource
- **Intelligent caching** dengan manajemen TTL
- **Batch processing** untuk efisiensi database
- **Worker pool tuning** untuk throughput optimal

## 🧪 Contoh Penggunaan

### 1. Mengirim Email Notification
```go
// Setup provider manager
providerManager := provider.NewProviderManager(logger)

// Register email provider
emailProvider, _ := email.NewEmailProvider(
    domain.ProviderConfig{
        ID:   "sendgrid-primary",
        Name: "SendGrid Primary",
        Type: domain.ProviderTypeEmail,
    },
    email.EmailConfig{
        APIKey:      "your-sendgrid-api-key",
        APIEndpoint: "https://api.sendgrid.com/v3/mail/send",
        FromEmail:   "noreply@yourapp.com",
        FromName:    "Your App",
    },
    circuitBreaker,
    logger,
    httpClient,
)
providerManager.RegisterProvider(emailProvider)

// Send notification via API
curl -X POST http://localhost:8080/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "email",
    "recipient": {
      "id": "user-123",
      "address": "user@example.com"
    },
    "content": {
      "subject": "Welcome!",
      "html": "<h1>Welcome to our service!</h1>"
    }
  }'
```

### 2. Monitoring Provider Health
```go
// Check provider health status
healthStatus := providerManager.GetHealthStatus(ctx)
channelStatus := providerManager.GetChannelStatus(ctx)

// API endpoint
GET /api/v1/notifications/providers/health
```

### 3. Batch Processing
```go
// Send multiple notifications
curl -X POST http://localhost:8080/api/v1/notifications/batch \
  -H "Content-Type: application/json" \
  -d '{
    "notifications": [
      {
        "channel": "email",
        "recipient": {"id": "user1", "address": "user1@example.com"},
        "content": {"subject": "Hello User 1"}
      },
      {
        "channel": "sms", 
        "recipient": {"id": "user2", "address": "+1234567890"},
        "content": {"body": "Hello User 2"}
      }
    ]
  }'
```