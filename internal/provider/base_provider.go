package provider

import (
	"context"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/pkg/circuitbreaker"
	"github.com/anuryadi/notification-service/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.uber.org/zap"
)

// BaseProvider provides common functionality for all providers
type BaseProvider struct {
	config         domain.ProviderConfig
	circuitBreaker *circuitbreaker.CircuitBreaker
	logger         *zap.Logger
	metrics        *ProviderMetrics
}

// ProviderMetrics holds Prometheus metrics for providers
type ProviderMetrics struct {
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	errorsTotal     *prometheus.CounterVec
	successRate     *prometheus.GaugeVec
}

// NewBaseProvider creates a new base provider
func NewBaseProvider(config domain.ProviderConfig, cb *circuitbreaker.CircuitBreaker, logger *zap.Logger) *BaseProvider {
	metrics := &ProviderMetrics{
		requestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_provider_requests_total",
				Help: "Total number of provider requests",
			},
			[]string{"provider_id", "provider_type", "status"},
		),
		requestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "notification_provider_request_duration_seconds",
				Help:    "Duration of provider requests",
				Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
			},
			[]string{"provider_id", "provider_type"},
		),
		errorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_provider_errors_total",
				Help: "Total number of provider errors",
			},
			[]string{"provider_id", "provider_type", "error_type"},
		),
		successRate: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "notification_provider_success_rate",
				Help: "Provider success rate percentage",
			},
			[]string{"provider_id", "provider_type"},
		),
	}

	return &BaseProvider{
		config:         config,
		circuitBreaker: cb,
		logger:         logger,
		metrics:        metrics,
	}
}

// ExecuteWithResilience executes a provider operation with resilience patterns
func (bp *BaseProvider) ExecuteWithResilience(
	ctx context.Context,
	operation func() (*domain.ProviderResponse, error),
) (*domain.ProviderResponse, error) {
	start := time.Now()

	// Record request attempt
	bp.metrics.requestsTotal.WithLabelValues(
		bp.config.ID,
		string(bp.config.Type),
		"attempted",
	).Inc()

	// Execute with circuit breaker protection
	var response *domain.ProviderResponse
	var err error

	cbErr := bp.circuitBreaker.Execute(ctx, func() error {
		response, err = operation()
		return err
	})

	duration := time.Since(start)
	bp.metrics.requestDuration.WithLabelValues(
		bp.config.ID,
		string(bp.config.Type),
	).Observe(duration.Seconds())

	// Handle circuit breaker errors
	if cbErr != nil {
		if cbErr == circuitbreaker.ErrCircuitOpen {
			bp.logger.Warn("Circuit breaker open for provider",
				zap.String("provider_id", bp.config.ID),
				zap.String("provider_type", string(bp.config.Type)),
			)

			bp.metrics.requestsTotal.WithLabelValues(
				bp.config.ID,
				string(bp.config.Type),
				"circuit_open",
			).Inc()

			return nil, errors.NewCircuitBreakerOpenError(bp.config.ID)
		}
		return nil, cbErr
	}

	// Handle operation errors
	if err != nil {
		bp.handleError(err)
		return nil, err
	}

	// Record success
	bp.metrics.requestsTotal.WithLabelValues(
		bp.config.ID,
		string(bp.config.Type),
		"success",
	).Inc()

	bp.logger.Debug("Provider request successful",
		zap.String("provider_id", bp.config.ID),
		zap.String("provider_type", string(bp.config.Type)),
		zap.Duration("duration", duration),
	)

	return response, nil
}

// handleError processes and categorizes provider errors
func (bp *BaseProvider) handleError(err error) {
	errorType := bp.classifyError(err)

	bp.metrics.errorsTotal.WithLabelValues(
		bp.config.ID,
		string(bp.config.Type),
		string(errorType),
	).Inc()

	bp.metrics.requestsTotal.WithLabelValues(
		bp.config.ID,
		string(bp.config.Type),
		"failed",
	).Inc()

	bp.logger.Error("Provider request failed",
		zap.String("provider_id", bp.config.ID),
		zap.String("provider_type", string(bp.config.Type)),
		zap.String("error_type", string(errorType)),
		zap.Error(err),
	)
}

// classifyError classifies errors for metrics and handling
func (bp *BaseProvider) classifyError(err error) domain.ErrorType {
	if notifErr := errors.GetNotificationError(err); notifErr != nil {
		return notifErr.ErrorType
	}

	// Simple classification based on error message
	errMsg := err.Error()
	switch {
	case contains(errMsg, "timeout", "deadline"):
		return domain.ErrorTypeTimeout
	case contains(errMsg, "connection", "network"):
		return domain.ErrorTypeNetwork
	case contains(errMsg, "rate limit", "too many requests"):
		return domain.ErrorTypeRateLimit
	case contains(errMsg, "unauthorized", "forbidden", "authentication"):
		return domain.ErrorTypeAuth
	case contains(errMsg, "invalid", "bad request", "validation"):
		return domain.ErrorTypeValidation
	default:
		return domain.ErrorTypeProvider
	}
}

// GetProviderInfo returns information about the provider
func (bp *BaseProvider) GetProviderInfo() domain.ProviderInfo {
	return domain.ProviderInfo{
		ID:   bp.config.ID,
		Name: bp.config.Name,
		Type: bp.config.Type,
	}
}

// GetHealthStatus returns the current health status
func (bp *BaseProvider) GetHealthStatus(ctx context.Context) domain.HealthStatus {
	metrics := bp.circuitBreaker.GetMetrics()

	switch metrics.State {
	case domain.CircuitStateClosed:
		// Check recent error rate
		if metrics.RequestCount > 0 {
			errorRate := float64(metrics.FailureCount) / float64(metrics.RequestCount)
			if errorRate > 0.1 { // 10% error rate threshold
				return domain.HealthStatusDegraded
			}
		}
		return domain.HealthStatusHealthy

	case domain.CircuitStateHalfOpen:
		return domain.HealthStatusDegraded

	case domain.CircuitStateOpen:
		return domain.HealthStatusUnhealthy

	default:
		return domain.HealthStatusUnhealthy
	}
}

// ValidateConfiguration validates the provider configuration
func (bp *BaseProvider) ValidateConfiguration(ctx context.Context) error {
	if bp.config.ID == "" {
		return errors.NewProviderConfigError("provider ID is required")
	}

	if bp.config.Name == "" {
		return errors.NewProviderConfigError("provider name is required")
	}

	if bp.config.Type == "" {
		return errors.NewProviderConfigError("provider type is required")
	}

	return nil
}

// Helper function to check if string contains any of the substrings
func contains(s string, substrings ...string) bool {
	for _, substr := range substrings {
		if len(s) >= len(substr) {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
		}
	}
	return false
}
