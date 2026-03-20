package retry

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	ErrMaxAttemptsExceeded = errors.New("maximum retry attempts exceeded")
	ErrContextCancelled    = errors.New("context cancelled during retry")
)

// RetryManager implements exponential backoff retry logic
type RetryManager struct {
	config          domain.RetryPolicy
	errorClassifier domain.ErrorClassifier
	metrics         *RetryMetrics
}

// RetryMetrics holds Prometheus metrics for retry operations
type RetryMetrics struct {
	attemptsTotal  *prometheus.CounterVec
	successesTotal *prometheus.CounterVec
	failuresTotal  *prometheus.CounterVec
	retriesTotal   *prometheus.CounterVec
	retryDelayHist *prometheus.HistogramVec
}

// NewRetryManager creates a new retry manager with the given configuration
func NewRetryManager(config domain.RetryPolicy, errorClassifier domain.ErrorClassifier) *RetryManager {
	metrics := &RetryMetrics{
		attemptsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_retry_attempts_total",
				Help: "Total number of retry attempts",
			},
			[]string{"operation", "attempt"},
		),
		successesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_retry_successes_total",
				Help: "Total number of successful operations after retries",
			},
			[]string{"operation", "final_attempt"},
		),
		failuresTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_retry_failures_total",
				Help: "Total number of failed operations after all retries",
			},
			[]string{"operation", "error_type"},
		),
		retriesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_retries_total",
				Help: "Total number of retries performed",
			},
			[]string{"operation"},
		),
		retryDelayHist: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "notification_retry_delay_seconds",
				Help:    "Histogram of retry delay durations",
				Buckets: prometheus.ExponentialBuckets(0.001, 2, 10), // 1ms to ~1s
			},
			[]string{"operation", "attempt"},
		),
	}

	return &RetryManager{
		config:          config,
		errorClassifier: errorClassifier,
		metrics:         metrics,
	}
}

// ExecuteWithRetry executes an operation with retry logic
func (rm *RetryManager) ExecuteWithRetry(ctx context.Context, operationName string, operation func() error) error {
	var lastErr error

	for attempt := 1; attempt <= rm.config.MaxAttempts; attempt++ {
		// Record attempt
		rm.metrics.attemptsTotal.WithLabelValues(operationName, fmt.Sprintf("%d", attempt)).Inc()

		// Execute the operation
		err := operation()

		if err == nil {
			// Success
			rm.metrics.successesTotal.WithLabelValues(operationName, fmt.Sprintf("%d", attempt)).Inc()
			return nil
		}

		lastErr = err

		// Check if we should retry
		if !rm.ShouldRetry(ctx, attempt, err) {
			break
		}

		// Don't delay after the last attempt
		if attempt == rm.config.MaxAttempts {
			break
		}

		// Calculate and apply delay
		delay := rm.CalculateDelay(attempt)
		rm.metrics.retryDelayHist.WithLabelValues(operationName, fmt.Sprintf("%d", attempt)).Observe(delay.Seconds())
		rm.metrics.retriesTotal.WithLabelValues(operationName).Inc()

		// Wait for delay or context cancellation
		select {
		case <-ctx.Done():
			rm.metrics.failuresTotal.WithLabelValues(operationName, "context_cancelled").Inc()
			return ErrContextCancelled
		case <-time.After(delay):
			// Continue to next attempt
		}
	}

	// All attempts failed
	errorType := "unknown"
	if rm.errorClassifier != nil {
		classification := rm.errorClassifier.ClassifyError(lastErr)
		errorType = string(classification.Type)
	}

	rm.metrics.failuresTotal.WithLabelValues(operationName, errorType).Inc()
	return fmt.Errorf("%w: %v", ErrMaxAttemptsExceeded, lastErr)
}

// ShouldRetry determines if an operation should be retried
func (rm *RetryManager) ShouldRetry(ctx context.Context, attempt int, err error) bool {
	// Check context cancellation
	if ctx.Err() != nil {
		return false
	}

	// Check if we've exceeded max attempts
	if attempt >= rm.config.MaxAttempts {
		return false
	}

	// Use error classifier if available
	if rm.errorClassifier != nil {
		return rm.errorClassifier.IsRetryable(err)
	}

	// Default: retry on any error
	return true
}

// CalculateDelay calculates the delay for the given attempt using exponential backoff
func (rm *RetryManager) CalculateDelay(attempt int) time.Duration {
	// Calculate base delay using exponential backoff
	delay := float64(rm.config.InitialDelay) * math.Pow(rm.config.BackoffMultiplier, float64(attempt-1))

	// Apply maximum delay limit
	if maxDelay := float64(rm.config.MaxDelay); delay > maxDelay {
		delay = maxDelay
	}

	// Apply jitter if enabled
	if rm.config.Jitter {
		// Add random jitter up to 10% of the delay
		jitter := delay * 0.1 * rand.Float64()
		delay += jitter
	}

	return time.Duration(delay)
}

// RetryableOperation represents an operation that can be retried
type RetryableOperation struct {
	Name      string
	Operation func() error
	Config    *domain.RetryPolicy // Optional: override default config
}

// ExecuteOperations executes multiple operations with retry logic
func (rm *RetryManager) ExecuteOperations(ctx context.Context, operations []RetryableOperation) []error {
	errors := make([]error, len(operations))

	for i, op := range operations {
		config := rm.config
		if op.Config != nil {
			config = *op.Config
		}

		// Create temporary retry manager with specific config if needed
		if op.Config != nil {
			tempRM := &RetryManager{
				config:          config,
				errorClassifier: rm.errorClassifier,
				metrics:         rm.metrics,
			}
			errors[i] = tempRM.ExecuteWithRetry(ctx, op.Name, op.Operation)
		} else {
			errors[i] = rm.ExecuteWithRetry(ctx, op.Name, op.Operation)
		}
	}

	return errors
}

// DelayedRetryManager manages delayed retries using Redis
type DelayedRetryManager struct {
	retryManager *RetryManager
	redisClient  RedisClient // Interface for Redis operations
}

// RedisClient interface for Redis operations
type RedisClient interface {
	ZAdd(ctx context.Context, key string, score float64, member interface{}) error
	ZRangeByScore(ctx context.Context, key string, min, max float64) ([]string, error)
	ZRem(ctx context.Context, key string, members ...interface{}) error
}

// NewDelayedRetryManager creates a new delayed retry manager
func NewDelayedRetryManager(retryManager *RetryManager, redisClient RedisClient) *DelayedRetryManager {
	return &DelayedRetryManager{
		retryManager: retryManager,
		redisClient:  redisClient,
	}
}

// ScheduleRetry schedules a retry for later execution
func (drm *DelayedRetryManager) ScheduleRetry(ctx context.Context, messageID string, delay time.Duration) error {
	executeAt := time.Now().Add(delay).Unix()
	return drm.redisClient.ZAdd(ctx, "notification:delayed_retries", float64(executeAt), messageID)
}

// ProcessDelayedRetries processes retries that are ready for execution
func (drm *DelayedRetryManager) ProcessDelayedRetries(ctx context.Context, processor func(messageID string) error) error {
	now := float64(time.Now().Unix())

	// Get messages ready for retry
	messageIDs, err := drm.redisClient.ZRangeByScore(ctx, "notification:delayed_retries", 0, now)
	if err != nil {
		return fmt.Errorf("failed to get delayed retries: %w", err)
	}

	for _, messageID := range messageIDs {
		// Process the retry
		err := processor(messageID)
		if err != nil {
			// Log error but continue processing other messages
			continue
		}

		// Remove from delayed retry queue
		drm.redisClient.ZRem(ctx, "notification:delayed_retries", messageID)
	}

	return nil
}

// DefaultErrorClassifier provides a default implementation of error classification
type DefaultErrorClassifier struct{}

// ClassifyError classifies an error for retry decisions
func (dec *DefaultErrorClassifier) ClassifyError(err error) domain.ErrorClassification {
	if err == nil {
		return domain.ErrorClassification{
			Type:      domain.ErrorTypeInternal,
			Retryable: false,
			Permanent: false,
			Severity:  domain.ErrorSeverityLow,
		}
	}

	// Simple classification based on error message
	errMsg := err.Error()

	switch {
	case contains(errMsg, "timeout", "connection", "network"):
		return domain.ErrorClassification{
			Type:      domain.ErrorTypeNetwork,
			Retryable: true,
			Permanent: false,
			Severity:  domain.ErrorSeverityMedium,
		}
	case contains(errMsg, "rate limit", "too many requests"):
		return domain.ErrorClassification{
			Type:       domain.ErrorTypeRateLimit,
			Retryable:  true,
			Permanent:  false,
			RetryAfter: timePtr(30 * time.Second),
			Severity:   domain.ErrorSeverityMedium,
		}
	case contains(errMsg, "unauthorized", "forbidden", "authentication"):
		return domain.ErrorClassification{
			Type:      domain.ErrorTypeAuth,
			Retryable: false,
			Permanent: true,
			Severity:  domain.ErrorSeverityHigh,
		}
	case contains(errMsg, "invalid", "bad request", "validation"):
		return domain.ErrorClassification{
			Type:      domain.ErrorTypeValidation,
			Retryable: false,
			Permanent: true,
			Severity:  domain.ErrorSeverityHigh,
		}
	default:
		return domain.ErrorClassification{
			Type:      domain.ErrorTypeInternal,
			Retryable: true,
			Permanent: false,
			Severity:  domain.ErrorSeverityMedium,
		}
	}
}

// IsRetryable checks if an error is retryable
func (dec *DefaultErrorClassifier) IsRetryable(err error) bool {
	classification := dec.ClassifyError(err)
	return classification.Retryable
}

// IsPermanent checks if an error is permanent
func (dec *DefaultErrorClassifier) IsPermanent(err error) bool {
	classification := dec.ClassifyError(err)
	return classification.Permanent
}

// IsRateLimited checks if an error is due to rate limiting
func (dec *DefaultErrorClassifier) IsRateLimited(err error) bool {
	classification := dec.ClassifyError(err)
	return classification.Type == domain.ErrorTypeRateLimit
}

// Helper functions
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

func timePtr(d time.Duration) *time.Duration {
	return &d
}
