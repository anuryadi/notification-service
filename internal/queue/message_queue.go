package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/pkg/cache"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/redis/go-redis/v9"
)

// QueueMessage represents a message in the queue
type QueueMessage struct {
	ID          string                         `json:"id"`
	Payload     domain.SendNotificationRequest `json:"payload"`
	Priority    domain.MessagePriority         `json:"priority"`
	Attempts    int                            `json:"attempts"`
	MaxAttempts int                            `json:"max_attempts"`
	CreatedAt   time.Time                      `json:"created_at"`
	ScheduledAt time.Time                      `json:"scheduled_at"`
	LastAttempt *time.Time                     `json:"last_attempt,omitempty"`
	Error       string                         `json:"error,omitempty"`
}

// MessageQueue interface defines queue operations
type MessageQueue interface {
	Enqueue(ctx context.Context, message *QueueMessage) error
	Dequeue(ctx context.Context, priority domain.MessagePriority) (*QueueMessage, error)
	DequeueAny(ctx context.Context) (*QueueMessage, error)
	RequeueWithDelay(ctx context.Context, message *QueueMessage, delay time.Duration) error
	MoveToDeadLetter(ctx context.Context, message *QueueMessage, reason string) error
	GetQueueMetrics(ctx context.Context) (*QueueMetrics, error)
	GetQueueSize(ctx context.Context, priority domain.MessagePriority) (int64, error)
	ProcessDelayedMessages(ctx context.Context) error
}

// RedisMessageQueue implements MessageQueue using Redis
type RedisMessageQueue struct {
	client  *redis.Client
	config  QueueConfig
	metrics *QueueMetricsCollector
}

// QueueConfig holds configuration for the message queue
type QueueConfig struct {
	MaxRetries           int
	DeadLetterTTL        time.Duration
	ProcessingTimeout    time.Duration
	BatchSize            int
	DelayedCheckInterval time.Duration
}

// QueueMetrics holds queue statistics
type QueueMetrics struct {
	QueueSizes      map[domain.MessagePriority]int64 `json:"queue_sizes"`
	ProcessingCount int64                            `json:"processing_count"`
	DeadLetterCount int64                            `json:"dead_letter_count"`
	DelayedCount    int64                            `json:"delayed_count"`
	TotalEnqueued   int64                            `json:"total_enqueued"`
	TotalProcessed  int64                            `json:"total_processed"`
	TotalFailed     int64                            `json:"total_failed"`
}

// QueueMetricsCollector holds Prometheus metrics for queues
type QueueMetricsCollector struct {
	queueSize      *prometheus.GaugeVec
	enqueuedTotal  *prometheus.CounterVec
	dequeuedTotal  *prometheus.CounterVec
	processedTotal *prometheus.CounterVec
	failedTotal    *prometheus.CounterVec
	processingTime *prometheus.HistogramVec
}

// NewRedisMessageQueue creates a new Redis-based message queue
func NewRedisMessageQueue(client *redis.Client, config QueueConfig) *RedisMessageQueue {
	metrics := &QueueMetricsCollector{
		queueSize: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "notification_queue_size",
				Help: "Current size of notification queues",
			},
			[]string{"priority"},
		),
		enqueuedTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_queue_enqueued_total",
				Help: "Total number of messages enqueued",
			},
			[]string{"priority"},
		),
		dequeuedTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_queue_dequeued_total",
				Help: "Total number of messages dequeued",
			},
			[]string{"priority"},
		),
		processedTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_queue_processed_total",
				Help: "Total number of messages processed successfully",
			},
			[]string{"priority"},
		),
		failedTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "notification_queue_failed_total",
				Help: "Total number of messages that failed processing",
			},
			[]string{"priority"},
		),
		processingTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "notification_queue_processing_duration_seconds",
				Help:    "Time spent processing messages",
				Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
			},
			[]string{"priority"},
		),
	}

	return &RedisMessageQueue{
		client:  client,
		config:  config,
		metrics: metrics,
	}
}

// Enqueue adds a message to the appropriate priority queue
func (rmq *RedisMessageQueue) Enqueue(ctx context.Context, message *QueueMessage) error {
	// Serialize message
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// Determine queue key based on priority and scheduling
	var queueKey string
	if message.ScheduledAt.After(time.Now()) {
		// Delayed message - add to delayed queue with score as timestamp
		queueKey = cache.DelayedQueueKey(message.ScheduledAt.Unix())
		score := float64(message.ScheduledAt.Unix())

		err = rmq.client.ZAdd(ctx, queueKey, redis.Z{
			Score:  score,
			Member: data,
		}).Err()
	} else {
		// Immediate message - add to priority queue
		queueKey = cache.MessageQueueKey(string(message.Priority))
		err = rmq.client.LPush(ctx, queueKey, data).Err()
	}

	if err != nil {
		return fmt.Errorf("failed to enqueue message: %w", err)
	}

	// Update metrics
	rmq.metrics.enqueuedTotal.WithLabelValues(string(message.Priority)).Inc()
	rmq.updateQueueSizeMetrics(ctx)

	return nil
}

// Dequeue removes and returns a message from the specified priority queue
func (rmq *RedisMessageQueue) Dequeue(ctx context.Context, priority domain.MessagePriority) (*QueueMessage, error) {
	queueKey := cache.MessageQueueKey(string(priority))

	// Use BRPOP for blocking dequeue with timeout
	result, err := rmq.client.BRPop(ctx, rmq.config.ProcessingTimeout, queueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // No message available
		}
		return nil, fmt.Errorf("failed to dequeue message: %w", err)
	}

	// Parse message
	var message QueueMessage
	if err := json.Unmarshal([]byte(result[1]), &message); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	// Update metrics
	rmq.metrics.dequeuedTotal.WithLabelValues(string(priority)).Inc()
	rmq.updateQueueSizeMetrics(ctx)

	return &message, nil
}

// DequeueAny removes and returns a message from any queue, prioritizing higher priority queues
func (rmq *RedisMessageQueue) DequeueAny(ctx context.Context) (*QueueMessage, error) {
	// Define priority order (highest to lowest)
	priorities := []domain.MessagePriority{
		domain.PriorityUrgent,
		domain.PriorityHigh,
		domain.PriorityNormal,
		domain.PriorityLow,
	}

	// Build queue keys in priority order
	queueKeys := make([]string, len(priorities))
	for i, priority := range priorities {
		queueKeys[i] = cache.MessageQueueKey(string(priority))
	}

	// Use BRPOP with multiple queues (Redis will check in order)
	result, err := rmq.client.BRPop(ctx, rmq.config.ProcessingTimeout, queueKeys...).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // No message available
		}
		return nil, fmt.Errorf("failed to dequeue message: %w", err)
	}

	// Parse message
	var message QueueMessage
	if err := json.Unmarshal([]byte(result[1]), &message); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	// Update metrics
	rmq.metrics.dequeuedTotal.WithLabelValues(string(message.Priority)).Inc()
	rmq.updateQueueSizeMetrics(ctx)

	return &message, nil
}

// RequeueWithDelay adds a message back to the queue with a delay
func (rmq *RedisMessageQueue) RequeueWithDelay(ctx context.Context, message *QueueMessage, delay time.Duration) error {
	// Update message metadata
	message.Attempts++
	now := time.Now()
	message.LastAttempt = &now
	message.ScheduledAt = now.Add(delay)

	// Check if max attempts exceeded
	if message.Attempts >= message.MaxAttempts {
		return rmq.MoveToDeadLetter(ctx, message, "max attempts exceeded")
	}

	// Re-enqueue with delay
	return rmq.Enqueue(ctx, message)
}

// MoveToDeadLetter moves a message to the dead letter queue
func (rmq *RedisMessageQueue) MoveToDeadLetter(ctx context.Context, message *QueueMessage, reason string) error {
	// Update message with failure reason
	message.Error = reason
	now := time.Now()
	message.LastAttempt = &now

	// Serialize message
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal dead letter message: %w", err)
	}

	// Add to dead letter queue with TTL
	err = rmq.client.LPush(ctx, cache.DeadLetterQueueKey, data).Err()
	if err != nil {
		return fmt.Errorf("failed to add message to dead letter queue: %w", err)
	}

	// Set TTL on dead letter queue
	rmq.client.Expire(ctx, cache.DeadLetterQueueKey, rmq.config.DeadLetterTTL)

	// Update metrics
	rmq.metrics.failedTotal.WithLabelValues(string(message.Priority)).Inc()

	return nil
}

// ProcessDelayedMessages moves delayed messages to appropriate queues when ready
func (rmq *RedisMessageQueue) ProcessDelayedMessages(ctx context.Context) error {
	now := time.Now().Unix()

	// Get all delayed queue keys (we need to scan for them)
	keys, err := rmq.client.Keys(ctx, "notification:queue:delayed:*").Result()
	if err != nil {
		return fmt.Errorf("failed to get delayed queue keys: %w", err)
	}

	for _, key := range keys {
		// Get messages ready for processing (score <= now)
		results, err := rmq.client.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
			Min: "0",
			Max: strconv.FormatInt(now, 10),
		}).Result()

		if err != nil {
			continue // Skip this key and continue with others
		}

		// Process each ready message
		for _, result := range results {
			// Parse message
			var message QueueMessage
			if err := json.Unmarshal([]byte(result.Member.(string)), &message); err != nil {
				continue // Skip invalid messages
			}

			// Move to appropriate priority queue
			queueKey := cache.MessageQueueKey(string(message.Priority))
			data, _ := json.Marshal(message)

			// Use pipeline for atomic operation
			pipe := rmq.client.Pipeline()
			pipe.LPush(ctx, queueKey, data)
			pipe.ZRem(ctx, key, result.Member)

			_, err := pipe.Exec(ctx)
			if err != nil {
				continue // Skip this message and continue
			}
		}
	}

	return nil
}

// GetQueueMetrics returns current queue metrics
func (rmq *RedisMessageQueue) GetQueueMetrics(ctx context.Context) (*QueueMetrics, error) {
	metrics := &QueueMetrics{
		QueueSizes: make(map[domain.MessagePriority]int64),
	}

	// Get queue sizes for each priority
	priorities := []domain.MessagePriority{
		domain.PriorityUrgent,
		domain.PriorityHigh,
		domain.PriorityNormal,
		domain.PriorityLow,
	}

	for _, priority := range priorities {
		size, err := rmq.GetQueueSize(ctx, priority)
		if err != nil {
			return nil, err
		}
		metrics.QueueSizes[priority] = size
	}

	// Get processing queue size
	processingSize, err := rmq.client.LLen(ctx, cache.ProcessingQueueKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get processing queue size: %w", err)
	}
	metrics.ProcessingCount = processingSize

	// Get dead letter queue size
	deadLetterSize, err := rmq.client.LLen(ctx, cache.DeadLetterQueueKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get dead letter queue size: %w", err)
	}
	metrics.DeadLetterCount = deadLetterSize

	// Get delayed messages count
	delayedKeys, err := rmq.client.Keys(ctx, "notification:queue:delayed:*").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get delayed queue keys: %w", err)
	}

	var delayedCount int64
	for _, key := range delayedKeys {
		count, err := rmq.client.ZCard(ctx, key).Result()
		if err != nil {
			continue
		}
		delayedCount += count
	}
	metrics.DelayedCount = delayedCount

	return metrics, nil
}

// GetQueueSize returns the size of a specific priority queue
func (rmq *RedisMessageQueue) GetQueueSize(ctx context.Context, priority domain.MessagePriority) (int64, error) {
	queueKey := cache.MessageQueueKey(string(priority))
	size, err := rmq.client.LLen(ctx, queueKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get queue size for priority %s: %w", priority, err)
	}
	return size, nil
}

// updateQueueSizeMetrics updates Prometheus metrics for queue sizes
func (rmq *RedisMessageQueue) updateQueueSizeMetrics(ctx context.Context) {
	priorities := []domain.MessagePriority{
		domain.PriorityUrgent,
		domain.PriorityHigh,
		domain.PriorityNormal,
		domain.PriorityLow,
	}

	for _, priority := range priorities {
		size, err := rmq.GetQueueSize(ctx, priority)
		if err == nil {
			rmq.metrics.queueSize.WithLabelValues(string(priority)).Set(float64(size))
		}
	}
}

// StartDelayedMessageProcessor starts a background goroutine to process delayed messages
func (rmq *RedisMessageQueue) StartDelayedMessageProcessor(ctx context.Context) {
	ticker := time.NewTicker(rmq.config.DelayedCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := rmq.ProcessDelayedMessages(ctx); err != nil {
				// Log error but continue processing
				// In a real implementation, you'd use a proper logger here
			}
		}
	}
}

// Cleanup removes empty delayed queues and expired messages
func (rmq *RedisMessageQueue) Cleanup(ctx context.Context) error {
	// Get all delayed queue keys
	keys, err := rmq.client.Keys(ctx, "notification:queue:delayed:*").Result()
	if err != nil {
		return fmt.Errorf("failed to get delayed queue keys: %w", err)
	}

	for _, key := range keys {
		// Check if queue is empty
		count, err := rmq.client.ZCard(ctx, key).Result()
		if err != nil {
			continue
		}

		if count == 0 {
			// Remove empty delayed queue
			rmq.client.Del(ctx, key)
		}
	}

	return nil
}
