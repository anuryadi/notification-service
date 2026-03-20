package errors

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
)

// Notification-specific error variables
var (
	// Provider errors
	ErrProviderUnavailable = errors.New("notification provider unavailable")
	ErrProviderRateLimit   = errors.New("provider rate limit exceeded")
	ErrProviderAuth        = errors.New("provider authentication failed")
	ErrProviderConfig      = errors.New("provider configuration invalid")
	ErrProviderTimeout     = errors.New("provider request timeout")

	// Template errors
	ErrTemplateNotFound        = errors.New("template not found")
	ErrTemplateInvalid         = errors.New("template invalid")
	ErrTemplateRenderFailed    = errors.New("template rendering failed")
	ErrTemplateVersionConflict = errors.New("template version conflict")

	// Message errors
	ErrMessageNotFound         = errors.New("message not found")
	ErrMessageExpired          = errors.New("message expired")
	ErrMessageAlreadyProcessed = errors.New("message already processed")
	ErrMessageInvalidRecipient = errors.New("invalid recipient")
	ErrMessageTooLarge         = errors.New("message too large")

	// Queue errors
	ErrQueueFull             = errors.New("message queue full")
	ErrQueueProcessingFailed = errors.New("queue processing failed")
	ErrDeadLetterQueue       = errors.New("message moved to dead letter queue")

	// Rate limiting errors
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrQuotaExceeded     = errors.New("quota exceeded")

	// Circuit breaker errors
	ErrCircuitBreakerOpen    = errors.New("circuit breaker open")
	ErrCircuitBreakerTimeout = errors.New("circuit breaker timeout")

	// Delivery errors
	ErrDeliveryFailed         = errors.New("delivery failed")
	ErrDeliveryTimeout        = errors.New("delivery timeout")
	ErrDeliveryRetryExhausted = errors.New("delivery retry attempts exhausted")
)

// NotificationError represents a notification-specific error with additional context
type NotificationError struct {
	*AppError
	ErrorType     domain.ErrorType     `json:"error_type"`
	Severity      domain.ErrorSeverity `json:"severity"`
	Retryable     bool                 `json:"retryable"`
	RetryAfter    *time.Duration       `json:"retry_after,omitempty"`
	ProviderID    string               `json:"provider_id,omitempty"`
	MessageID     string               `json:"message_id,omitempty"`
	TemplateID    string               `json:"template_id,omitempty"`
	RecipientID   string               `json:"recipient_id,omitempty"`
	CorrelationID string               `json:"correlation_id,omitempty"`
}

// Error implements the error interface
func (ne *NotificationError) Error() string {
	if ne.AppError != nil {
		return ne.AppError.Error()
	}
	return "notification error"
}

// NewNotificationError creates a new notification error
func NewNotificationError(
	baseErr error,
	message string,
	statusCode int,
	errorType domain.ErrorType,
	severity domain.ErrorSeverity,
	retryable bool,
) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        baseErr,
			Message:    message,
			StatusCode: statusCode,
		},
		ErrorType: errorType,
		Severity:  severity,
		Retryable: retryable,
	}
}

// Provider error constructors
func NewProviderUnavailableError(providerID string, details interface{}) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrProviderUnavailable,
			Message:    fmt.Sprintf("Provider %s is unavailable", providerID),
			StatusCode: http.StatusServiceUnavailable,
			Details:    details,
		},
		ErrorType:  domain.ErrorTypeProvider,
		Severity:   domain.ErrorSeverityHigh,
		Retryable:  true,
		ProviderID: providerID,
	}
}

func NewProviderRateLimitError(providerID string, retryAfter time.Duration) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrProviderRateLimit,
			Message:    fmt.Sprintf("Rate limit exceeded for provider %s", providerID),
			StatusCode: http.StatusTooManyRequests,
		},
		ErrorType:  domain.ErrorTypeRateLimit,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  true,
		RetryAfter: &retryAfter,
		ProviderID: providerID,
	}
}

func NewProviderAuthError(providerID string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrProviderAuth,
			Message:    fmt.Sprintf("Authentication failed for provider %s", providerID),
			StatusCode: http.StatusUnauthorized,
		},
		ErrorType:  domain.ErrorTypeAuth,
		Severity:   domain.ErrorSeverityHigh,
		Retryable:  false,
		ProviderID: providerID,
	}
}

func NewProviderConfigError(message string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrProviderConfig,
			Message:    message,
			StatusCode: http.StatusBadRequest,
		},
		ErrorType: domain.ErrorTypeValidation,
		Severity:  domain.ErrorSeverityHigh,
		Retryable: false,
	}
}

func NewProviderTimeoutError(providerID string, timeout time.Duration) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrProviderTimeout,
			Message:    fmt.Sprintf("Provider %s request timeout after %v", providerID, timeout),
			StatusCode: http.StatusGatewayTimeout,
		},
		ErrorType:  domain.ErrorTypeTimeout,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  true,
		ProviderID: providerID,
	}
}

// Template error constructors
func NewTemplateNotFoundError(templateID string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrTemplateNotFound,
			Message:    fmt.Sprintf("Template %s not found", templateID),
			StatusCode: http.StatusNotFound,
		},
		ErrorType:  domain.ErrorTypeValidation,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  false,
		TemplateID: templateID,
	}
}

func NewTemplateRenderError(templateID string, renderErr error) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrTemplateRenderFailed,
			Message:    fmt.Sprintf("Failed to render template %s: %v", templateID, renderErr),
			StatusCode: http.StatusBadRequest,
			Details:    renderErr.Error(),
		},
		ErrorType:  domain.ErrorTypeValidation,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  false,
		TemplateID: templateID,
	}
}

func NewTemplateVersionConflictError(templateID string, currentVersion, requestedVersion int) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrTemplateVersionConflict,
			Message:    fmt.Sprintf("Template %s version conflict: current=%d, requested=%d", templateID, currentVersion, requestedVersion),
			StatusCode: http.StatusConflict,
		},
		ErrorType:  domain.ErrorTypeValidation,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  false,
		TemplateID: templateID,
	}
}

// Message error constructors
func NewMessageNotFoundError(messageID string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrMessageNotFound,
			Message:    fmt.Sprintf("Message %s not found", messageID),
			StatusCode: http.StatusNotFound,
		},
		ErrorType: domain.ErrorTypeValidation,
		Severity:  domain.ErrorSeverityMedium,
		Retryable: false,
		MessageID: messageID,
	}
}

func NewMessageExpiredError(messageID string, expiredAt time.Time) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrMessageExpired,
			Message:    fmt.Sprintf("Message %s expired at %v", messageID, expiredAt),
			StatusCode: http.StatusGone,
		},
		ErrorType: domain.ErrorTypeValidation,
		Severity:  domain.ErrorSeverityLow,
		Retryable: false,
		MessageID: messageID,
	}
}

func NewInvalidRecipientError(recipientID string, reason string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrMessageInvalidRecipient,
			Message:    fmt.Sprintf("Invalid recipient %s: %s", recipientID, reason),
			StatusCode: http.StatusBadRequest,
		},
		ErrorType:   domain.ErrorTypeValidation,
		Severity:    domain.ErrorSeverityMedium,
		Retryable:   false,
		RecipientID: recipientID,
	}
}

// Queue error constructors
func NewQueueFullError(queueName string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrQueueFull,
			Message:    fmt.Sprintf("Queue %s is full", queueName),
			StatusCode: http.StatusServiceUnavailable,
		},
		ErrorType: domain.ErrorTypeInternal,
		Severity:  domain.ErrorSeverityHigh,
		Retryable: true,
	}
}

func NewDeadLetterQueueError(messageID string, reason string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrDeadLetterQueue,
			Message:    fmt.Sprintf("Message %s moved to dead letter queue: %s", messageID, reason),
			StatusCode: http.StatusUnprocessableEntity,
		},
		ErrorType: domain.ErrorTypeInternal,
		Severity:  domain.ErrorSeverityHigh,
		Retryable: false,
		MessageID: messageID,
	}
}

// Rate limiting error constructors
func NewRateLimitExceededError(identifier string, retryAfter time.Duration) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrRateLimitExceeded,
			Message:    fmt.Sprintf("Rate limit exceeded for %s", identifier),
			StatusCode: http.StatusTooManyRequests,
		},
		ErrorType:  domain.ErrorTypeRateLimit,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  true,
		RetryAfter: &retryAfter,
	}
}

// Circuit breaker error constructors
func NewCircuitBreakerOpenError(providerID string) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrCircuitBreakerOpen,
			Message:    fmt.Sprintf("Circuit breaker open for provider %s", providerID),
			StatusCode: http.StatusServiceUnavailable,
		},
		ErrorType:  domain.ErrorTypeProvider,
		Severity:   domain.ErrorSeverityHigh,
		Retryable:  true,
		ProviderID: providerID,
	}
}

// Delivery error constructors
func NewDeliveryFailedError(messageID, providerID string, reason error) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrDeliveryFailed,
			Message:    fmt.Sprintf("Delivery failed for message %s via provider %s: %v", messageID, providerID, reason),
			StatusCode: http.StatusBadGateway,
			Details:    reason.Error(),
		},
		ErrorType:  domain.ErrorTypeProvider,
		Severity:   domain.ErrorSeverityMedium,
		Retryable:  true,
		MessageID:  messageID,
		ProviderID: providerID,
	}
}

func NewDeliveryRetryExhaustedError(messageID string, attempts int) *NotificationError {
	return &NotificationError{
		AppError: &AppError{
			Err:        ErrDeliveryRetryExhausted,
			Message:    fmt.Sprintf("Delivery retry exhausted for message %s after %d attempts", messageID, attempts),
			StatusCode: http.StatusUnprocessableEntity,
		},
		ErrorType: domain.ErrorTypeInternal,
		Severity:  domain.ErrorSeverityHigh,
		Retryable: false,
		MessageID: messageID,
	}
}

// Helper functions for error classification
func IsNotificationError(err error) bool {
	var notifErr *NotificationError
	return errors.As(err, &notifErr)
}

func GetNotificationError(err error) *NotificationError {
	var notifErr *NotificationError
	if errors.As(err, &notifErr) {
		return notifErr
	}
	return nil
}

func IsRetryableError(err error) bool {
	if notifErr := GetNotificationError(err); notifErr != nil {
		return notifErr.Retryable
	}
	return false
}

func GetRetryAfter(err error) *time.Duration {
	if notifErr := GetNotificationError(err); notifErr != nil {
		return notifErr.RetryAfter
	}
	return nil
}

func GetErrorSeverity(err error) domain.ErrorSeverity {
	if notifErr := GetNotificationError(err); notifErr != nil {
		return notifErr.Severity
	}
	return domain.ErrorSeverityMedium
}

func GetErrorType(err error) domain.ErrorType {
	if notifErr := GetNotificationError(err); notifErr != nil {
		return notifErr.ErrorType
	}
	return domain.ErrorTypeInternal
}

// WithContext adds context information to a notification error
func (ne *NotificationError) WithContext(correlationID, messageID, providerID string) *NotificationError {
	ne.CorrelationID = correlationID
	if messageID != "" {
		ne.MessageID = messageID
	}
	if providerID != "" {
		ne.ProviderID = providerID
	}
	return ne
}

// WithRetryAfter sets the retry after duration
func (ne *NotificationError) WithRetryAfter(duration time.Duration) *NotificationError {
	ne.RetryAfter = &duration
	return ne
}

// ToMap converts the notification error to a map for logging/serialization
func (ne *NotificationError) ToMap() map[string]interface{} {
	result := map[string]interface{}{
		"error_type": ne.ErrorType,
		"severity":   ne.Severity,
		"retryable":  ne.Retryable,
		"message":    ne.Error(),
	}

	if ne.RetryAfter != nil {
		result["retry_after"] = ne.RetryAfter.String()
	}
	if ne.ProviderID != "" {
		result["provider_id"] = ne.ProviderID
	}
	if ne.MessageID != "" {
		result["message_id"] = ne.MessageID
	}
	if ne.TemplateID != "" {
		result["template_id"] = ne.TemplateID
	}
	if ne.RecipientID != "" {
		result["recipient_id"] = ne.RecipientID
	}
	if ne.CorrelationID != "" {
		result["correlation_id"] = ne.CorrelationID
	}
	if ne.AppError != nil && ne.AppError.Details != nil {
		result["details"] = ne.AppError.Details
	}

	return result
}
