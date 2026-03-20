package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/pkg/circuitbreaker"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.uber.org/zap"
)

// MessageProcessor defines the interface for processing messages
type MessageProcessor interface {
	ProcessMessage(ctx context.Context, message *QueueMessage) error
}

// WorkerPool manages a pool of workers for processing messages
type WorkerPool struct {
	queue          MessageQueue
	processor      MessageProcessor
	circuitBreaker *circuitbreaker.Manager
	config         WorkerPoolConfig
	logger         *zap.Logger
	metrics        *WorkerPoolMetrics

	// Internal state
	workers      []*Worker
	workerWG     sync.WaitGroup
	shutdownCh   chan struct{}
	shutdownOnce sync.Once
	isRunning    bool
	mu           sync.RWMutex
}

// WorkerPoolConfig holds configuration for the worker pool
type WorkerPoolConfig struct {
	MaxWorkers        int
	BatchSize         int
	ProcessingTimeout time.Duration
	ShutdownTimeout   time.Duration
	RetryDelay        time.Duration
	MaxRetries        int
}

// Worker represents a single worker in the pool
type Worker struct {
	id        int
	pool      *WorkerPool
	stopCh    chan struct{}
	stoppedCh chan struct{}
	isRunning bool
	mu        sync.RWMutex
}

// WorkerPoolMetrics holds Prometheus metrics for the worker pool
type WorkerPoolMetrics struct {
	activeWorkers     prometheus.Gauge
	messagesProcessed *prometheus.CounterVec
	processingTime    *prometheus.HistogramVec
	processingErrors  *prometheus.CounterVec
	workerUtilization prometheus.Histogram
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(
	queue MessageQueue,
	processor MessageProcessor,
	circuitBreaker *circuitbreaker.Manager,
	config WorkerPoolConfig,
	logger *zap.Logger,
) *WorkerPool {
	metrics := &WorkerPoolMetrics{
		activeWorkers: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "notification_worker_pool_active_workers",
			Help: "Number of active workers in the pool",
		}),
		messagesProcessed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_worker_pool_messages_processed_total",
				Help: "Total number of messages processed by workers",
			},
			[]string{"worker_id", "status"},
		),
		processingTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "notification_worker_pool_processing_duration_seconds",
				Help:    "Time spent processing messages",
				Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
			},
			[]string{"worker_id"},
		),
		processingErrors: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_worker_pool_processing_errors_total",
				Help: "Total number of processing errors",
			},
			[]string{"worker_id", "error_type"},
		),
		workerUtilization: promauto.NewHistogram(prometheus.HistogramOpts{
			Name:    "notification_worker_pool_utilization",
			Help:    "Worker utilization percentage",
			Buckets: prometheus.LinearBuckets(0, 10, 11), // 0% to 100% in 10% increments
		}),
	}

	return &WorkerPool{
		queue:          queue,
		processor:      processor,
		circuitBreaker: circuitBreaker,
		config:         config,
		logger:         logger,
		metrics:        metrics,
		shutdownCh:     make(chan struct{}),
	}
}

// Start starts the worker pool
func (wp *WorkerPool) Start(ctx context.Context) error {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	if wp.isRunning {
		return fmt.Errorf("worker pool is already running")
	}

	wp.logger.Info("Starting worker pool",
		zap.Int("max_workers", wp.config.MaxWorkers),
		zap.Int("batch_size", wp.config.BatchSize),
	)

	// Create and start workers
	wp.workers = make([]*Worker, wp.config.MaxWorkers)
	for i := 0; i < wp.config.MaxWorkers; i++ {
		worker := &Worker{
			id:        i,
			pool:      wp,
			stopCh:    make(chan struct{}),
			stoppedCh: make(chan struct{}),
		}
		wp.workers[i] = worker

		wp.workerWG.Add(1)
		go worker.run(ctx)
	}

	wp.isRunning = true
	wp.metrics.activeWorkers.Set(float64(wp.config.MaxWorkers))

	// Start utilization monitoring
	go wp.monitorUtilization(ctx)

	return nil
}

// Stop gracefully stops the worker pool
func (wp *WorkerPool) Stop(ctx context.Context) error {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	if !wp.isRunning {
		return nil
	}

	wp.logger.Info("Stopping worker pool")

	wp.shutdownOnce.Do(func() {
		close(wp.shutdownCh)
	})

	// Stop all workers
	for _, worker := range wp.workers {
		worker.stop()
	}

	// Wait for all workers to stop with timeout
	done := make(chan struct{})
	go func() {
		wp.workerWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		wp.logger.Info("All workers stopped gracefully")
	case <-time.After(wp.config.ShutdownTimeout):
		wp.logger.Warn("Worker pool shutdown timeout exceeded")
	case <-ctx.Done():
		wp.logger.Warn("Context cancelled during worker pool shutdown")
	}

	wp.isRunning = false
	wp.metrics.activeWorkers.Set(0)

	return nil
}

// IsRunning returns whether the worker pool is currently running
func (wp *WorkerPool) IsRunning() bool {
	wp.mu.RLock()
	defer wp.mu.RUnlock()
	return wp.isRunning
}

// GetMetrics returns current worker pool metrics
func (wp *WorkerPool) GetMetrics() WorkerPoolStatus {
	wp.mu.RLock()
	defer wp.mu.RUnlock()

	activeCount := 0
	for _, worker := range wp.workers {
		if worker.isRunning {
			activeCount++
		}
	}

	return WorkerPoolStatus{
		TotalWorkers:  len(wp.workers),
		ActiveWorkers: activeCount,
		IsRunning:     wp.isRunning,
	}
}

// WorkerPoolStatus represents the current status of the worker pool
type WorkerPoolStatus struct {
	TotalWorkers  int  `json:"total_workers"`
	ActiveWorkers int  `json:"active_workers"`
	IsRunning     bool `json:"is_running"`
}

// run is the main worker loop
func (w *Worker) run(ctx context.Context) {
	defer w.pool.workerWG.Done()
	defer close(w.stoppedCh)

	w.mu.Lock()
	w.isRunning = true
	w.mu.Unlock()

	w.pool.logger.Debug("Worker started", zap.Int("worker_id", w.id))

	for {
		select {
		case <-w.stopCh:
			w.pool.logger.Debug("Worker stopping", zap.Int("worker_id", w.id))
			return
		case <-w.pool.shutdownCh:
			w.pool.logger.Debug("Worker stopping due to pool shutdown", zap.Int("worker_id", w.id))
			return
		case <-ctx.Done():
			w.pool.logger.Debug("Worker stopping due to context cancellation", zap.Int("worker_id", w.id))
			return
		default:
			// Try to process a message
			w.processNextMessage(ctx)
		}
	}
}

// processNextMessage attempts to process the next available message
func (w *Worker) processNextMessage(ctx context.Context) {
	// Create a timeout context for message processing
	processCtx, cancel := context.WithTimeout(ctx, w.pool.config.ProcessingTimeout)
	defer cancel()

	// Dequeue message with priority
	message, err := w.pool.queue.DequeueAny(processCtx)
	if err != nil {
		w.pool.logger.Error("Failed to dequeue message",
			zap.Int("worker_id", w.id),
			zap.Error(err),
		)
		w.pool.metrics.processingErrors.WithLabelValues(
			fmt.Sprintf("worker_%d", w.id),
			"dequeue_error",
		).Inc()
		return
	}

	if message == nil {
		// No message available, continue
		return
	}

	// Process the message
	start := time.Now()
	err = w.processMessage(processCtx, message)
	duration := time.Since(start)

	// Update metrics
	w.pool.metrics.processingTime.WithLabelValues(
		fmt.Sprintf("worker_%d", w.id),
	).Observe(duration.Seconds())

	if err != nil {
		w.pool.logger.Error("Failed to process message",
			zap.Int("worker_id", w.id),
			zap.String("message_id", message.ID),
			zap.Error(err),
		)

		w.pool.metrics.messagesProcessed.WithLabelValues(
			fmt.Sprintf("worker_%d", w.id),
			"failed",
		).Inc()

		// Handle retry logic
		w.handleProcessingError(processCtx, message, err)
	} else {
		w.pool.logger.Debug("Message processed successfully",
			zap.Int("worker_id", w.id),
			zap.String("message_id", message.ID),
			zap.Duration("duration", duration),
		)

		w.pool.metrics.messagesProcessed.WithLabelValues(
			fmt.Sprintf("worker_%d", w.id),
			"success",
		).Inc()
	}
}

// processMessage processes a single message with circuit breaker protection
func (w *Worker) processMessage(ctx context.Context, message *QueueMessage) error {
	// Use circuit breaker for provider calls
	providerID := "notification_processor" // This would be dynamic based on message content

	return w.pool.circuitBreaker.ExecuteWithCircuitBreaker(
		ctx,
		providerID,
		func() error {
			return w.pool.processor.ProcessMessage(ctx, message)
		},
	)
}

// handleProcessingError handles errors during message processing
func (w *Worker) handleProcessingError(ctx context.Context, message *QueueMessage, err error) {
	// Determine if error is retryable
	retryable := w.isRetryableError(err)

	if retryable && message.Attempts < message.MaxAttempts {
		// Calculate retry delay (exponential backoff)
		delay := w.calculateRetryDelay(message.Attempts)

		w.pool.logger.Info("Requeuing message for retry",
			zap.String("message_id", message.ID),
			zap.Int("attempt", message.Attempts),
			zap.Duration("delay", delay),
		)

		// Requeue with delay
		if requeueErr := w.pool.queue.RequeueWithDelay(ctx, message, delay); requeueErr != nil {
			w.pool.logger.Error("Failed to requeue message",
				zap.String("message_id", message.ID),
				zap.Error(requeueErr),
			)
		}
	} else {
		// Move to dead letter queue
		reason := fmt.Sprintf("Processing failed: %v", err)
		if message.Attempts >= message.MaxAttempts {
			reason = fmt.Sprintf("Max attempts (%d) exceeded: %v", message.MaxAttempts, err)
		}

		w.pool.logger.Warn("Moving message to dead letter queue",
			zap.String("message_id", message.ID),
			zap.String("reason", reason),
		)

		if dlqErr := w.pool.queue.MoveToDeadLetter(ctx, message, reason); dlqErr != nil {
			w.pool.logger.Error("Failed to move message to dead letter queue",
				zap.String("message_id", message.ID),
				zap.Error(dlqErr),
			)
		}
	}
}

// isRetryableError determines if an error is retryable
func (w *Worker) isRetryableError(err error) bool {
	// This would use the error classifier from the retry package
	// For now, simple heuristic
	if err == nil {
		return false
	}

	errMsg := err.Error()
	retryableErrors := []string{
		"timeout",
		"connection",
		"network",
		"temporary",
		"rate limit",
	}

	for _, retryableErr := range retryableErrors {
		if contains(errMsg, retryableErr) {
			return true
		}
	}

	return false
}

// calculateRetryDelay calculates the delay for retry using exponential backoff
func (w *Worker) calculateRetryDelay(attempt int) time.Duration {
	// Exponential backoff: 1s, 2s, 4s, 8s, 16s (max)
	delay := w.pool.config.RetryDelay * time.Duration(1<<uint(attempt-1))
	maxDelay := 16 * time.Second

	if delay > maxDelay {
		delay = maxDelay
	}

	return delay
}

// stop stops the worker
func (w *Worker) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.isRunning {
		return
	}

	close(w.stopCh)
	w.isRunning = false

	// Wait for worker to stop
	<-w.stoppedCh
}

// monitorUtilization monitors worker pool utilization
func (wp *WorkerPool) monitorUtilization(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-wp.shutdownCh:
			return
		case <-ticker.C:
			wp.updateUtilizationMetrics()
		}
	}
}

// updateUtilizationMetrics updates worker utilization metrics
func (wp *WorkerPool) updateUtilizationMetrics() {
	wp.mu.RLock()
	defer wp.mu.RUnlock()

	if !wp.isRunning {
		return
	}

	activeCount := 0
	for _, worker := range wp.workers {
		worker.mu.RLock()
		if worker.isRunning {
			activeCount++
		}
		worker.mu.RUnlock()
	}

	utilization := float64(activeCount) / float64(len(wp.workers)) * 100
	wp.metrics.workerUtilization.Observe(utilization)
}

// Helper function (same as in retry package)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}()
}
