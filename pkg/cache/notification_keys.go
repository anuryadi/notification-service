package cache

import (
	"fmt"
	"time"
)

// Redis key patterns for notification service
const (
	// Template caching keys
	TemplateKeyPattern       = "notification:template:%d:%d"        // template_id:version
	TemplateByNameKeyPattern = "notification:template:name:%s:%s"   // name:channel
	TemplateActiveKeyPattern = "notification:template:active:%s:%s" // name:channel

	// Rate limiting keys
	RateLimitUserKeyPattern     = "notification:rate_limit:user:%s:%d"     // user_id:window_start
	RateLimitProviderKeyPattern = "notification:rate_limit:provider:%s:%d" // provider_id:window_start
	RateLimitAPIKeyPattern      = "notification:rate_limit:api:%s:%d"      // api_key:window_start

	// Circuit breaker keys
	CircuitBreakerKeyPattern = "notification:circuit_breaker:%s" // provider_id

	// Delivery status caching keys
	DeliveryStatusKeyPattern = "notification:delivery_status:%s" // message_external_id

	// Provider health caching keys
	ProviderHealthKeyPattern = "notification:provider_health:%s" // provider_id

	// Recipient caching keys
	RecipientKeyPattern           = "notification:recipient:%d"     // recipient_id
	RecipientByExternalKeyPattern = "notification:recipient:ext:%s" // external_id

	// Message queue keys
	MessageQueueKeyPattern = "notification:queue:%s" // priority (low, normal, high, urgent)
	DeadLetterQueueKey     = "notification:queue:dead_letter"
	ProcessingQueueKey     = "notification:queue:processing"
	DelayedQueueKeyPattern = "notification:queue:delayed:%d" // unix_timestamp

	// Provider configuration keys
	ProviderConfigKeyPattern = "notification:provider:config:%s" // provider_id

	// Metrics and analytics keys
	MetricsKeyPattern = "notification:metrics:%s:%s" // metric_type:time_bucket
)

// TTL constants for different cache types
const (
	TemplateTTL       = 1 * time.Hour
	RecipientTTL      = 30 * time.Minute
	ProviderTTL       = 5 * time.Minute
	DeliveryTTL       = 24 * time.Hour
	RateLimitTTL      = 1 * time.Hour
	CircuitBreakerTTL = 5 * time.Minute
	ProviderHealthTTL = 30 * time.Second
	MetricsTTL        = 1 * time.Hour
)

// Key generation functions
func TemplateKey(templateID int64, version int) string {
	return fmt.Sprintf(TemplateKeyPattern, templateID, version)
}

func TemplateByNameKey(name, channel string) string {
	return fmt.Sprintf(TemplateByNameKeyPattern, name, channel)
}

func TemplateActiveKey(name, channel string) string {
	return fmt.Sprintf(TemplateActiveKeyPattern, name, channel)
}

func RateLimitUserKey(userID string, windowStart int64) string {
	return fmt.Sprintf(RateLimitUserKeyPattern, userID, windowStart)
}

func RateLimitProviderKey(providerID string, windowStart int64) string {
	return fmt.Sprintf(RateLimitProviderKeyPattern, providerID, windowStart)
}

func RateLimitAPIKey(apiKey string, windowStart int64) string {
	return fmt.Sprintf(RateLimitAPIKeyPattern, apiKey, windowStart)
}

func CircuitBreakerKey(providerID string) string {
	return fmt.Sprintf(CircuitBreakerKeyPattern, providerID)
}

func DeliveryStatusKey(messageExternalID string) string {
	return fmt.Sprintf(DeliveryStatusKeyPattern, messageExternalID)
}

func ProviderHealthKey(providerID string) string {
	return fmt.Sprintf(ProviderHealthKeyPattern, providerID)
}

func RecipientKey(recipientID int64) string {
	return fmt.Sprintf(RecipientKeyPattern, recipientID)
}

func RecipientByExternalKey(externalID string) string {
	return fmt.Sprintf(RecipientByExternalKeyPattern, externalID)
}

func MessageQueueKey(priority string) string {
	return fmt.Sprintf(MessageQueueKeyPattern, priority)
}

func DelayedQueueKey(unixTimestamp int64) string {
	return fmt.Sprintf(DelayedQueueKeyPattern, unixTimestamp)
}

func ProviderConfigKey(providerID string) string {
	return fmt.Sprintf(ProviderConfigKeyPattern, providerID)
}

func MetricsKey(metricType, timeBucket string) string {
	return fmt.Sprintf(MetricsKeyPattern, metricType, timeBucket)
}

// Cache configuration structure
type NotificationCacheConfig struct {
	TemplateTTL       time.Duration
	RecipientTTL      time.Duration
	ProviderTTL       time.Duration
	DeliveryTTL       time.Duration
	RateLimitTTL      time.Duration
	CircuitBreakerTTL time.Duration
	ProviderHealthTTL time.Duration
	MetricsTTL        time.Duration
	MaxMemoryMB       int
}

// Default cache configuration
func DefaultNotificationCacheConfig() *NotificationCacheConfig {
	return &NotificationCacheConfig{
		TemplateTTL:       TemplateTTL,
		RecipientTTL:      RecipientTTL,
		ProviderTTL:       ProviderTTL,
		DeliveryTTL:       DeliveryTTL,
		RateLimitTTL:      RateLimitTTL,
		CircuitBreakerTTL: CircuitBreakerTTL,
		ProviderHealthTTL: ProviderHealthTTL,
		MetricsTTL:        MetricsTTL,
		MaxMemoryMB:       512,
	}
}
