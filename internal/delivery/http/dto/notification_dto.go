package dto

import (
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
)

// SendNotificationRequest represents the HTTP request for sending a notification
type SendNotificationRequest struct {
	ExternalID  string                     `json:"external_id,omitempty" validate:"omitempty,max=255"`
	Channel     domain.NotificationChannel `json:"channel" validate:"required,oneof=email sms push whatsapp"`
	Recipient   RecipientDTO               `json:"recipient" validate:"required"`
	Content     map[string]interface{}     `json:"content" validate:"required"`
	TemplateID  *string                    `json:"template_id,omitempty" validate:"omitempty,max=255"`
	Priority    domain.MessagePriority     `json:"priority,omitempty" validate:"omitempty,oneof=low normal high urgent"`
	ScheduledAt *time.Time                 `json:"scheduled_at,omitempty"`
	ExpiresAt   *time.Time                 `json:"expires_at,omitempty"`
}

// RecipientDTO represents a notification recipient
type RecipientDTO struct {
	ID       string                 `json:"id" validate:"required,max=255"`
	Address  string                 `json:"address" validate:"required,max=500"`
	Name     string                 `json:"name,omitempty" validate:"omitempty,max=255"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SendNotificationResponse represents the HTTP response for sending a notification
type SendNotificationResponse struct {
	MessageID   string                `json:"message_id"`
	ExternalID  string                `json:"external_id,omitempty"`
	Status      domain.DeliveryStatus `json:"status"`
	ScheduledAt *time.Time            `json:"scheduled_at,omitempty"`
	CreatedAt   time.Time             `json:"created_at"`
}

// DeliveryStatusResponse represents the HTTP response for delivery status
type DeliveryStatusResponse struct {
	MessageID        string                     `json:"message_id"`
	ExternalID       string                     `json:"external_id,omitempty"`
	Status           domain.DeliveryStatus      `json:"status"`
	Channel          domain.NotificationChannel `json:"channel"`
	Recipient        RecipientDTO               `json:"recipient"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
	DeliveryAttempts []DeliveryAttemptDTO       `json:"delivery_attempts,omitempty"`
}

// DeliveryAttemptDTO represents a delivery attempt
type DeliveryAttemptDTO struct {
	ID                string                 `json:"id"`
	ProviderID        string                 `json:"provider_id"`
	ProviderMessageID *string                `json:"provider_message_id,omitempty"`
	Status            domain.DeliveryStatus  `json:"status"`
	AttemptedAt       time.Time              `json:"attempted_at"`
	DeliveredAt       *time.Time             `json:"delivered_at,omitempty"`
	ErrorMessage      *string                `json:"error_message,omitempty"`
	ResponseData      map[string]interface{} `json:"response_data,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
}

// MessageStatsResponse represents message statistics
type MessageStatsResponse struct {
	Total     int64 `json:"total"`
	Delivered int64 `json:"delivered"`
	Failed    int64 `json:"failed"`
	Pending   int64 `json:"pending"`
	Sent      int64 `json:"sent"`
}

// BatchSendRequest represents a batch notification request
type BatchSendRequest struct {
	Notifications []SendNotificationRequest `json:"notifications" validate:"required,min=1,max=100,dive"`
}

// BatchSendResponse represents a batch notification response
type BatchSendResponse struct {
	Results []BatchResultDTO `json:"results"`
	Summary BatchSummaryDTO  `json:"summary"`
}

// BatchResultDTO represents individual batch result
type BatchResultDTO struct {
	Success   bool   `json:"success"`
	MessageID string `json:"message_id,omitempty"`
	Status    string `json:"status,omitempty"`
	Error     string `json:"error,omitempty"`
}

// BatchSummaryDTO represents batch processing summary
type BatchSummaryDTO struct {
	Total    int `json:"total"`
	Success  int `json:"success"`
	Failures int `json:"failures"`
}

// ProviderHealthResponse represents provider health status
type ProviderHealthResponse struct {
	Status    string                       `json:"status"`
	Providers map[string]ProviderStatusDTO `json:"providers"`
	Channels  map[string]ChannelStatusDTO  `json:"channels"`
	Timestamp time.Time                    `json:"timestamp"`
}

// ProviderStatusDTO represents individual provider status
type ProviderStatusDTO struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Type    string              `json:"type"`
	Status  domain.HealthStatus `json:"status"`
	Metrics ProviderMetricsDTO  `json:"metrics,omitempty"`
}

// ChannelStatusDTO represents channel status
type ChannelStatusDTO struct {
	Channel   domain.NotificationChannel `json:"channel"`
	Status    domain.HealthStatus        `json:"status"`
	Providers []string                   `json:"providers"`
}

// ProviderMetricsDTO represents provider metrics
type ProviderMetricsDTO struct {
	RequestsTotal  int64      `json:"requests_total"`
	SuccessRate    float64    `json:"success_rate"`
	AverageLatency float64    `json:"average_latency_ms"`
	ErrorRate      float64    `json:"error_rate"`
	LastRequestAt  *time.Time `json:"last_request_at,omitempty"`
}

// WebhookPayload represents a generic webhook payload
type WebhookPayload struct {
	ProviderID        string                 `json:"provider_id"`
	MessageID         string                 `json:"message_id"`
	ProviderMessageID string                 `json:"provider_message_id"`
	Status            string                 `json:"status"`
	Timestamp         time.Time              `json:"timestamp"`
	Data              map[string]interface{} `json:"data,omitempty"`
}

// PaginationRequest represents pagination parameters
type PaginationRequest struct {
	Limit  int `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset int `query:"offset" validate:"omitempty,min=0"`
}

// PaginationResponse represents pagination metadata
type PaginationResponse struct {
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	Count   int  `json:"count"`
	HasMore bool `json:"has_more"`
}

// TimeRangeRequest represents time range parameters
type TimeRangeRequest struct {
	From *time.Time `query:"from"`
	To   *time.Time `query:"to"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string      `json:"error"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
	Code    string      `json:"code,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ConvertToRecipientDomain converts RecipientDTO to domain.Recipient
func (r RecipientDTO) ConvertToRecipientDomain() domain.Recipient {
	return domain.Recipient{
		ID:       r.ID,
		Address:  r.Address,
		Name:     r.Name,
		Metadata: r.Metadata,
	}
}

// ConvertFromRecipientDomain converts domain.Recipient to RecipientDTO
func ConvertFromRecipientDomain(r domain.Recipient) RecipientDTO {
	return RecipientDTO{
		ID:       r.ID,
		Address:  r.Address,
		Name:     r.Name,
		Metadata: r.Metadata,
	}
}

// ConvertToDeliveryAttemptDTO converts domain.DeliveryAttempt to DeliveryAttemptDTO
func ConvertToDeliveryAttemptDTO(attempt *domain.DeliveryAttempt) DeliveryAttemptDTO {
	return DeliveryAttemptDTO{
		ID:                attempt.ID,
		ProviderID:        attempt.ProviderID,
		ProviderMessageID: attempt.ProviderMessageID,
		Status:            attempt.Status,
		AttemptedAt:       attempt.AttemptedAt,
		DeliveredAt:       attempt.DeliveredAt,
		ErrorMessage:      attempt.ErrorMessage,
		ResponseData:      attempt.ResponseData,
		CreatedAt:         attempt.CreatedAt,
	}
}

// ConvertToMessageStatsDTO converts domain.MessageStats to MessageStatsResponse
func ConvertToMessageStatsDTO(stats *domain.MessageStats) MessageStatsResponse {
	return MessageStatsResponse{
		Total:     stats.Total,
		Delivered: stats.Delivered,
		Failed:    stats.Failed,
		Pending:   stats.Pending,
		Sent:      stats.Sent,
	}
}
