package circuitbreaker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
)

var (
	ErrCircuitOpen     = errors.New("circuit breaker is open")
	ErrTooManyRequests = errors.New("too many requests")
)

// CircuitBreaker implements the circuit breaker pattern for provider reliability
type CircuitBreaker struct {
	mu                   sync.RWMutex
	config               domain.CircuitBreakerConfig
	state                domain.CircuitState
	failureCount         int64
	successCount         int64
	requestCount         int64
	lastFailureTime      *time.Time
	lastSuccessTime      *time.Time
	nextRetryTime        *time.Time
	consecutiveFailures  int
	consecutiveSuccesses int
	windowStart          time.Time
}

// NewCircuitBreaker creates a new circuit breaker with the given configuration
func NewCircuitBreaker(config domain.CircuitBreakerConfig) *CircuitBreaker {
	return &CircuitBreaker{
		config:      config,
		state:       domain.CircuitStateClosed,
		windowStart: time.Now(),
	}
}

// Execute runs the given operation with circuit breaker protection
func (cb *CircuitBreaker) Execute(ctx context.Context, operation func() error) error {
	// Check if we can proceed with the request
	if !cb.canProceed() {
		return ErrCircuitOpen
	}

	// Execute the operation
	err := operation()

	// Record the result
	cb.recordResult(err)

	return err
}

// canProceed determines if the circuit breaker allows the request to proceed
func (cb *CircuitBreaker) canProceed() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()

	// Reset window if monitoring period has passed
	if now.Sub(cb.windowStart) >= cb.config.MonitoringPeriod {
		cb.resetWindow(now)
	}

	switch cb.state {
	case domain.CircuitStateClosed:
		return true

	case domain.CircuitStateOpen:
		// Check if we should transition to half-open
		if cb.nextRetryTime != nil && now.After(*cb.nextRetryTime) {
			cb.state = domain.CircuitStateHalfOpen
			cb.consecutiveSuccesses = 0
			return true
		}
		return false

	case domain.CircuitStateHalfOpen:
		// Allow limited requests in half-open state
		return cb.consecutiveSuccesses < cb.config.MinRequests

	default:
		return false
	}
}

// recordResult records the result of an operation and updates circuit breaker state
func (cb *CircuitBreaker) recordResult(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	cb.requestCount++

	if err != nil {
		cb.recordFailure(now)
	} else {
		cb.recordSuccess(now)
	}

	cb.updateState(now)
}

// recordFailure records a failed operation
func (cb *CircuitBreaker) recordFailure(now time.Time) {
	cb.failureCount++
	cb.consecutiveFailures++
	cb.consecutiveSuccesses = 0
	cb.lastFailureTime = &now
}

// recordSuccess records a successful operation
func (cb *CircuitBreaker) recordSuccess(now time.Time) {
	cb.successCount++
	cb.consecutiveSuccesses++
	cb.consecutiveFailures = 0
	cb.lastSuccessTime = &now
}

// updateState updates the circuit breaker state based on current metrics
func (cb *CircuitBreaker) updateState(now time.Time) {
	switch cb.state {
	case domain.CircuitStateClosed:
		// Check if we should open the circuit
		if cb.shouldOpen() {
			cb.state = domain.CircuitStateOpen
			nextRetry := now.Add(cb.config.RecoveryTimeout)
			cb.nextRetryTime = &nextRetry
		}

	case domain.CircuitStateHalfOpen:
		// Check if we should close or open the circuit
		if cb.consecutiveSuccesses >= cb.config.MinRequests {
			// Enough successful requests, close the circuit
			cb.state = domain.CircuitStateClosed
			cb.nextRetryTime = nil
		} else if cb.consecutiveFailures > 0 {
			// Any failure in half-open state opens the circuit
			cb.state = domain.CircuitStateOpen
			nextRetry := now.Add(cb.config.RecoveryTimeout)
			cb.nextRetryTime = &nextRetry
		}
	}
}

// shouldOpen determines if the circuit should be opened based on failure threshold
func (cb *CircuitBreaker) shouldOpen() bool {
	// Need minimum requests to consider opening
	if cb.requestCount < int64(cb.config.MinRequests) {
		return false
	}

	// Check if consecutive failures exceed threshold
	return cb.consecutiveFailures >= cb.config.FailureThreshold
}

// resetWindow resets the monitoring window
func (cb *CircuitBreaker) resetWindow(now time.Time) {
	cb.windowStart = now
	cb.failureCount = 0
	cb.successCount = 0
	cb.requestCount = 0
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() domain.CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// GetMetrics returns the current metrics of the circuit breaker
func (cb *CircuitBreaker) GetMetrics() domain.CircuitBreakerMetrics {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return domain.CircuitBreakerMetrics{
		State:                cb.state,
		FailureCount:         cb.failureCount,
		SuccessCount:         cb.successCount,
		RequestCount:         cb.requestCount,
		LastFailureTime:      cb.lastFailureTime,
		LastSuccessTime:      cb.lastSuccessTime,
		NextRetryTime:        cb.nextRetryTime,
		ConsecutiveFailures:  cb.consecutiveFailures,
		ConsecutiveSuccesses: cb.consecutiveSuccesses,
	}
}

// ForceOpen forces the circuit breaker to open state
func (cb *CircuitBreaker) ForceOpen() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = domain.CircuitStateOpen
	now := time.Now()
	nextRetry := now.Add(cb.config.RecoveryTimeout)
	cb.nextRetryTime = &nextRetry
}

// ForceClose forces the circuit breaker to closed state
func (cb *CircuitBreaker) ForceClose() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = domain.CircuitStateClosed
	cb.nextRetryTime = nil
	cb.consecutiveFailures = 0
}

// Reset resets the circuit breaker to initial state
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = domain.CircuitStateClosed
	cb.failureCount = 0
	cb.successCount = 0
	cb.requestCount = 0
	cb.lastFailureTime = nil
	cb.lastSuccessTime = nil
	cb.nextRetryTime = nil
	cb.consecutiveFailures = 0
	cb.consecutiveSuccesses = 0
	cb.windowStart = time.Now()
}

// String returns a string representation of the circuit breaker state
func (cb *CircuitBreaker) String() string {
	metrics := cb.GetMetrics()
	return fmt.Sprintf(
		"CircuitBreaker{state=%s, failures=%d, successes=%d, requests=%d, consecutive_failures=%d}",
		metrics.State,
		metrics.FailureCount,
		metrics.SuccessCount,
		metrics.RequestCount,
		metrics.ConsecutiveFailures,
	)
}
