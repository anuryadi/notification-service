package circuitbreaker

import (
	"context"
	"sync"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Manager manages multiple circuit breakers for different providers
type Manager struct {
	mu              sync.RWMutex
	circuitBreakers map[string]*CircuitBreaker
	defaultConfig   domain.CircuitBreakerConfig
	metrics         *CircuitBreakerMetrics
}

// CircuitBreakerMetrics holds Prometheus metrics for circuit breakers
type CircuitBreakerMetrics struct {
	stateGauge     *prometheus.GaugeVec
	requestsTotal  *prometheus.CounterVec
	failuresTotal  *prometheus.CounterVec
	successesTotal *prometheus.CounterVec
	stateChanges   *prometheus.CounterVec
}

// NewManager creates a new circuit breaker manager
func NewManager(defaultConfig domain.CircuitBreakerConfig) *Manager {
	metrics := &CircuitBreakerMetrics{
		stateGauge: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "notification_circuit_breaker_state",
				Help: "Current state of circuit breakers (0=closed, 1=half-open, 2=open)",
			},
			[]string{"provider_id"},
		),
		requestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_circuit_breaker_requests_total",
				Help: "Total number of requests through circuit breakers",
			},
			[]string{"provider_id", "state"},
		),
		failuresTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_circuit_breaker_failures_total",
				Help: "Total number of failures recorded by circuit breakers",
			},
			[]string{"provider_id"},
		),
		successesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_circuit_breaker_successes_total",
				Help: "Total number of successes recorded by circuit breakers",
			},
			[]string{"provider_id"},
		),
		stateChanges: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_circuit_breaker_state_changes_total",
				Help: "Total number of state changes in circuit breakers",
			},
			[]string{"provider_id", "from_state", "to_state"},
		),
	}

	return &Manager{
		circuitBreakers: make(map[string]*CircuitBreaker),
		defaultConfig:   defaultConfig,
		metrics:         metrics,
	}
}

// GetCircuitBreaker returns a circuit breaker for the given provider ID
func (m *Manager) GetCircuitBreaker(providerID string) *CircuitBreaker {
	m.mu.RLock()
	cb, exists := m.circuitBreakers[providerID]
	m.mu.RUnlock()

	if exists {
		return cb
	}

	// Create new circuit breaker if it doesn't exist
	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	if cb, exists := m.circuitBreakers[providerID]; exists {
		return cb
	}

	cb = NewCircuitBreaker(m.defaultConfig)
	m.circuitBreakers[providerID] = cb

	// Initialize metrics for this provider
	m.updateMetrics(providerID, cb)

	return cb
}

// ExecuteWithCircuitBreaker executes an operation with circuit breaker protection
func (m *Manager) ExecuteWithCircuitBreaker(ctx context.Context, providerID string, operation func() error) error {
	cb := m.GetCircuitBreaker(providerID)

	// Record the current state for metrics
	currentState := cb.GetState()
	m.metrics.requestsTotal.WithLabelValues(providerID, string(currentState)).Inc()

	// Execute with circuit breaker
	err := cb.Execute(ctx, operation)

	// Update metrics after execution
	m.updateMetrics(providerID, cb)

	return err
}

// ConfigureCircuitBreaker configures a circuit breaker for a specific provider
func (m *Manager) ConfigureCircuitBreaker(providerID string, config domain.CircuitBreakerConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cb := NewCircuitBreaker(config)
	m.circuitBreakers[providerID] = cb

	// Initialize metrics for this provider
	m.updateMetrics(providerID, cb)
}

// GetAllMetrics returns metrics for all circuit breakers
func (m *Manager) GetAllMetrics() map[string]domain.CircuitBreakerMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	metrics := make(map[string]domain.CircuitBreakerMetrics)
	for providerID, cb := range m.circuitBreakers {
		metrics[providerID] = cb.GetMetrics()
	}

	return metrics
}

// GetProviderMetrics returns metrics for a specific provider
func (m *Manager) GetProviderMetrics(providerID string) *domain.CircuitBreakerMetrics {
	m.mu.RLock()
	cb, exists := m.circuitBreakers[providerID]
	m.mu.RUnlock()

	if !exists {
		return nil
	}

	metrics := cb.GetMetrics()
	return &metrics
}

// ForceOpenAll forces all circuit breakers to open state
func (m *Manager) ForceOpenAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for providerID, cb := range m.circuitBreakers {
		cb.ForceOpen()
		m.updateMetrics(providerID, cb)
	}
}

// ForceCloseAll forces all circuit breakers to closed state
func (m *Manager) ForceCloseAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for providerID, cb := range m.circuitBreakers {
		cb.ForceClose()
		m.updateMetrics(providerID, cb)
	}
}

// ResetAll resets all circuit breakers to initial state
func (m *Manager) ResetAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for providerID, cb := range m.circuitBreakers {
		cb.Reset()
		m.updateMetrics(providerID, cb)
	}
}

// StartHealthChecker starts a background goroutine to perform health checks
func (m *Manager) StartHealthChecker(ctx context.Context, interval time.Duration, healthCheck func(providerID string) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.performHealthChecks(healthCheck)
		}
	}
}

// performHealthChecks performs health checks on all providers
func (m *Manager) performHealthChecks(healthCheck func(providerID string) error) {
	m.mu.RLock()
	providers := make([]string, 0, len(m.circuitBreakers))
	for providerID := range m.circuitBreakers {
		providers = append(providers, providerID)
	}
	m.mu.RUnlock()

	for _, providerID := range providers {
		go func(pid string) {
			err := healthCheck(pid)
			cb := m.GetCircuitBreaker(pid)

			if err != nil {
				cb.recordResult(err)
			} else {
				cb.recordResult(nil)
			}

			m.updateMetrics(pid, cb)
		}(providerID)
	}
}

// updateMetrics updates Prometheus metrics for a circuit breaker
func (m *Manager) updateMetrics(providerID string, cb *CircuitBreaker) {
	metrics := cb.GetMetrics()

	// Update state gauge
	var stateValue float64
	switch metrics.State {
	case domain.CircuitStateClosed:
		stateValue = 0
	case domain.CircuitStateHalfOpen:
		stateValue = 1
	case domain.CircuitStateOpen:
		stateValue = 2
	}
	m.metrics.stateGauge.WithLabelValues(providerID).Set(stateValue)

	// Note: Counters are updated in ExecuteWithCircuitBreaker method
	// to avoid double counting
}

// Cleanup removes unused circuit breakers
func (m *Manager) Cleanup(maxIdleTime time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for providerID, cb := range m.circuitBreakers {
		metrics := cb.GetMetrics()

		// Check if circuit breaker has been idle
		var lastActivity time.Time
		if metrics.LastSuccessTime != nil {
			lastActivity = *metrics.LastSuccessTime
		}
		if metrics.LastFailureTime != nil && metrics.LastFailureTime.After(lastActivity) {
			lastActivity = *metrics.LastFailureTime
		}

		if now.Sub(lastActivity) > maxIdleTime {
			delete(m.circuitBreakers, providerID)
			// Clean up metrics
			m.metrics.stateGauge.DeleteLabelValues(providerID)
		}
	}
}
