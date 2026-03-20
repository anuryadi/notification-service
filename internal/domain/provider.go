package domain

import (
	"context"
	"time"
)

// ProviderType represents the type of notification provider
type ProviderType string

const (
	ProviderTypeEmail    ProviderType = "email"
	ProviderTypeSMS      ProviderType = "sms"
	ProviderTypePush     ProviderType = "push"
	ProviderTypeWhatsApp ProviderType = "whatsapp"
)

// CircuitState represents the state of a circuit breaker
type CircuitState string

const (
	CircuitStateClosed   CircuitState = "closed"
	CircuitStateOpen     CircuitState = "open"
	CircuitStateHalfOpen CircuitState = "half_open"
)

// HealthStatus represents the health status of a provider
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

// ProviderMessage represents a message to be sent through a provider
type ProviderMessage struct {
	ID        string          `json:"id"`
	Recipient string          `json:"recipient"`
	Content   MessageContent  `json:"content"`
	Metadata  MessageMetadata `json:"metadata"`
	Priority  MessagePriority `json:"priority"`
}

// MessageContent represents the content of a message
type MessageContent struct {
	Subject *string `json:"subject,omitempty"`
	Body    string  `json:"body"`
	Format  string  `json:"format"` // "text", "html", "markdown"
}

// MessageMetadata represents metadata for a message
type MessageMetadata struct {
	CorrelationID string                 `json:"correlation_id"`
	TenantID      string                 `json:"tenant_id"`
	UserID        string                 `json:"user_id"`
	Tags          map[string]string      `json:"tags"`
	CustomData    map[string]interface{} `json:"custom_data"`
}

// ProviderResponse represents a response from a provider
type ProviderResponse struct {
	ProviderMessageID string                 `json:"provider_message_id"`
	Status            DeliveryStatus         `json:"status"`
	EstimatedDelivery *time.Time             `json:"estimated_delivery,omitempty"`
	TrackingURL       *string                `json:"tracking_url,omitempty"`
	Cost              *float64               `json:"cost,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	Error             *ProviderError         `json:"error,omitempty"`
}

// ProviderError represents an error from a provider
type ProviderError struct {
	Code       string         `json:"code"`
	Message    string         `json:"message"`
	Retryable  bool           `json:"retryable"`
	RetryAfter *time.Duration `json:"retry_after,omitempty"`
	Permanent  bool           `json:"permanent"`
}

// ProviderDeliveryStatus represents delivery status from a provider
type ProviderDeliveryStatus struct {
	ProviderMessageID string                 `json:"provider_message_id"`
	Status            DeliveryStatus         `json:"status"`
	DeliveredAt       *time.Time             `json:"delivered_at,omitempty"`
	ErrorMessage      *string                `json:"error_message,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
}

// ProviderConfig represents configuration for a provider
type ProviderConfig struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Type           ProviderType           `json:"type"`
	Enabled        bool                   `json:"enabled"`
	Priority       int                    `json:"priority"` // Lower number = higher priority
	RateLimit      RateLimitConfig        `json:"rate_limit"`
	CircuitBreaker CircuitBreakerConfig   `json:"circuit_breaker"`
	Credentials    map[string]string      `json:"credentials"`
	Settings       map[string]interface{} `json:"settings"`
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	RequestsPerSecond int           `json:"requests_per_second"`
	BurstSize         int           `json:"burst_size"`
	WindowSize        time.Duration `json:"window_size"`
}

// CircuitBreakerConfig represents circuit breaker configuration
type CircuitBreakerConfig struct {
	FailureThreshold int           `json:"failure_threshold"`
	RecoveryTimeout  time.Duration `json:"recovery_timeout"`
	MonitoringPeriod time.Duration `json:"monitoring_period"`
	MinRequests      int           `json:"min_requests"`
}

// Provider interfaces
type ProviderGateway interface {
	SendMessage(ctx context.Context, message *ProviderMessage) (*ProviderResponse, error)
	GetDeliveryStatus(ctx context.Context, providerMessageID string) (*ProviderDeliveryStatus, error)
	ValidateConfiguration(ctx context.Context) error
	GetHealthStatus(ctx context.Context) HealthStatus
	GetProviderInfo() ProviderInfo
}

// ProviderInfo represents information about a provider
type ProviderInfo struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Type         ProviderType `json:"type"`
	Version      string       `json:"version"`
	Capabilities []string     `json:"capabilities"`
}

// CircuitBreaker interface for provider reliability
type CircuitBreaker interface {
	Execute(ctx context.Context, operation func() error) error
	GetState() CircuitState
	GetMetrics() CircuitBreakerMetrics
	ForceOpen()
	ForceClose()
	Reset()
}

// CircuitBreakerMetrics represents metrics for circuit breaker
type CircuitBreakerMetrics struct {
	State                CircuitState `json:"state"`
	FailureCount         int64        `json:"failure_count"`
	SuccessCount         int64        `json:"success_count"`
	RequestCount         int64        `json:"request_count"`
	LastFailureTime      *time.Time   `json:"last_failure_time,omitempty"`
	LastSuccessTime      *time.Time   `json:"last_success_time,omitempty"`
	NextRetryTime        *time.Time   `json:"next_retry_time,omitempty"`
	ConsecutiveFailures  int          `json:"consecutive_failures"`
	ConsecutiveSuccesses int          `json:"consecutive_successes"`
}

// ProviderManager interface for managing multiple providers
type ProviderManager interface {
	GetProvider(ctx context.Context, providerType ProviderType, priority int) (ProviderGateway, error)
	GetHealthyProvider(ctx context.Context, providerType ProviderType) (ProviderGateway, error)
	RegisterProvider(provider ProviderGateway, config ProviderConfig) error
	UnregisterProvider(providerID string) error
	GetProviderMetrics(ctx context.Context, providerID string) (*ProviderMetrics, error)
	ListProviders(ctx context.Context, providerType *ProviderType) ([]ProviderInfo, error)
}

// ProviderMetrics represents metrics for a provider
type ProviderMetrics struct {
	ProviderID         string                `json:"provider_id"`
	TotalRequests      int64                 `json:"total_requests"`
	SuccessfulRequests int64                 `json:"successful_requests"`
	FailedRequests     int64                 `json:"failed_requests"`
	AverageLatency     time.Duration         `json:"average_latency"`
	ErrorRate          float64               `json:"error_rate"`
	CircuitBreaker     CircuitBreakerMetrics `json:"circuit_breaker"`
	RateLimit          RateLimitMetrics      `json:"rate_limit"`
	LastUpdated        time.Time             `json:"last_updated"`
}

// RateLimitMetrics represents rate limiting metrics
type RateLimitMetrics struct {
	RequestsInWindow int            `json:"requests_in_window"`
	WindowStart      time.Time      `json:"window_start"`
	WindowEnd        time.Time      `json:"window_end"`
	IsLimited        bool           `json:"is_limited"`
	RetryAfter       *time.Duration `json:"retry_after,omitempty"`
}

// RetryPolicy represents retry configuration
type RetryPolicy struct {
	MaxAttempts       int           `json:"max_attempts"`
	InitialDelay      time.Duration `json:"initial_delay"`
	MaxDelay          time.Duration `json:"max_delay"`
	BackoffMultiplier float64       `json:"backoff_multiplier"`
	Jitter            bool          `json:"jitter"`
}

// RetryManager interface for handling retries
type RetryManager interface {
	ShouldRetry(ctx context.Context, attempt int, err error) bool
	CalculateDelay(attempt int) time.Duration
	ExecuteWithRetry(ctx context.Context, operation func() error) error
}

// ErrorClassifier interface for classifying errors
type ErrorClassifier interface {
	ClassifyError(err error) ErrorClassification
	IsRetryable(err error) bool
	IsPermanent(err error) bool
	IsRateLimited(err error) bool
}

// ErrorClassification represents the classification of an error
type ErrorClassification struct {
	Type       ErrorType      `json:"type"`
	Retryable  bool           `json:"retryable"`
	Permanent  bool           `json:"permanent"`
	RetryAfter *time.Duration `json:"retry_after,omitempty"`
	Severity   ErrorSeverity  `json:"severity"`
}

// ErrorType represents the type of error
type ErrorType string

const (
	ErrorTypeNetwork    ErrorType = "network"
	ErrorTypeTimeout    ErrorType = "timeout"
	ErrorTypeRateLimit  ErrorType = "rate_limit"
	ErrorTypeAuth       ErrorType = "authentication"
	ErrorTypeValidation ErrorType = "validation"
	ErrorTypeProvider   ErrorType = "provider"
	ErrorTypeInternal   ErrorType = "internal"
)

// ErrorSeverity represents the severity of an error
type ErrorSeverity string

const (
	ErrorSeverityLow      ErrorSeverity = "low"
	ErrorSeverityMedium   ErrorSeverity = "medium"
	ErrorSeverityHigh     ErrorSeverity = "high"
	ErrorSeverityCritical ErrorSeverity = "critical"
)
