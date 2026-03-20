package domain

import (
	"context"
	"time"
)

// NotificationChannel represents the delivery channel for notifications
type NotificationChannel string

const (
	ChannelEmail    NotificationChannel = "email"
	ChannelSMS      NotificationChannel = "sms"
	ChannelPush     NotificationChannel = "push"
	ChannelWhatsApp NotificationChannel = "whatsapp"
)

// MessagePriority represents the priority level of a message
type MessagePriority string

const (
	PriorityLow    MessagePriority = "low"
	PriorityNormal MessagePriority = "normal"
	PriorityHigh   MessagePriority = "high"
	PriorityUrgent MessagePriority = "urgent"
)

// DeliveryStatus represents the current status of message delivery
type DeliveryStatus string

const (
	DeliveryStatusPending    DeliveryStatus = "pending"
	DeliveryStatusQueued     DeliveryStatus = "queued"
	DeliveryStatusProcessing DeliveryStatus = "processing"
	DeliveryStatusSent       DeliveryStatus = "sent"
	DeliveryStatusDelivered  DeliveryStatus = "delivered"
	DeliveryStatusFailed     DeliveryStatus = "failed"
	DeliveryStatusExpired    DeliveryStatus = "expired"
	DeliveryStatusCancelled  DeliveryStatus = "cancelled"
)

// Message represents a notification message in the system
type Message struct {
	ID          string                 `json:"id" db:"id"`
	ExternalID  string                 `json:"external_id" db:"external_id"`
	Channel     NotificationChannel    `json:"channel" db:"channel"`
	Recipient   Recipient              `json:"recipient"`
	Content     map[string]interface{} `json:"content" db:"content"`
	TemplateID  *string                `json:"template_id,omitempty" db:"template_id"`
	Priority    MessagePriority        `json:"priority" db:"priority"`
	Status      DeliveryStatus         `json:"status" db:"status"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty" db:"scheduled_at"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

// Template represents a message template
type Template struct {
	ID              int64                  `json:"id" db:"id"`
	Name            string                 `json:"name" db:"name"`
	Channel         NotificationChannel    `json:"channel" db:"channel"`
	Version         int                    `json:"version" db:"version"`
	IsActive        bool                   `json:"is_active" db:"is_active"`
	SubjectTemplate *string                `json:"subject_template,omitempty" db:"subject_template"`
	BodyTemplate    string                 `json:"body_template" db:"body_template"`
	Variables       []string               `json:"variables" db:"variables"`
	Locales         map[string]interface{} `json:"locales" db:"locales"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
}

// DeliveryAttempt represents an attempt to deliver a message
type DeliveryAttempt struct {
	ID                string                 `json:"id" db:"id"`
	MessageID         string                 `json:"message_id" db:"message_id"`
	ProviderID        string                 `json:"provider_id" db:"provider_id"`
	ProviderMessageID *string                `json:"provider_message_id,omitempty" db:"provider_message_id"`
	Status            DeliveryStatus         `json:"status" db:"status"`
	AttemptedAt       time.Time              `json:"attempted_at" db:"attempted_at"`
	DeliveredAt       *time.Time             `json:"delivered_at,omitempty" db:"delivered_at"`
	ErrorMessage      *string                `json:"error_message,omitempty" db:"error_message"`
	ResponseData      map[string]interface{} `json:"response_data,omitempty" db:"response_data"`
	CreatedAt         time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at" db:"updated_at"`
}

// Recipient represents a notification recipient
type Recipient struct {
	ID       string                 `json:"id" db:"recipient_id"`
	Address  string                 `json:"address" db:"recipient_address"`
	Name     string                 `json:"name,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Repository interfaces following existing patterns
type MessageRepository interface {
	Create(ctx context.Context, message *Message) error
	GetByID(ctx context.Context, id int64) (*Message, error)
	GetByExternalID(ctx context.Context, externalID string) (*Message, error)
	UpdateStatus(ctx context.Context, id int64, status DeliveryStatus) error
	GetPendingMessages(ctx context.Context, limit int) ([]Message, error)
	GetMessagesByRecipient(ctx context.Context, recipientID int64, limit, offset int) ([]Message, int64, error)
}

type TemplateRepository interface {
	Create(ctx context.Context, template *Template) error
	GetByID(ctx context.Context, id int64) (*Template, error)
	GetByNameAndChannel(ctx context.Context, name string, channel NotificationChannel) (*Template, error)
	GetActiveByNameAndChannel(ctx context.Context, name string, channel NotificationChannel) (*Template, error)
	UpdateVersion(ctx context.Context, id int64, version int) error
	GetVersionHistory(ctx context.Context, name string, channel NotificationChannel) ([]Template, error)
}

type DeliveryAttemptRepository interface {
	Create(ctx context.Context, attempt *DeliveryAttempt) error
	GetByMessageID(ctx context.Context, messageID int64) ([]DeliveryAttempt, error)
	GetFailedAttempts(ctx context.Context, maxAttempts int) ([]DeliveryAttempt, error)
}

type RecipientRepository interface {
	Create(ctx context.Context, recipient *Recipient) error
	GetByID(ctx context.Context, id int64) (*Recipient, error)
	GetByExternalID(ctx context.Context, externalID string) (*Recipient, error)
	UpdatePreferences(ctx context.Context, id int64, preferences map[string]interface{}) error
}

// Usecase interfaces following existing patterns
type NotificationUsecase interface {
	SendNotification(ctx context.Context, request *SendNotificationRequest) (*SendNotificationResponse, error)
	GetDeliveryStatus(ctx context.Context, messageID string) (*DeliveryStatusResponse, error)
	RetryFailedMessage(ctx context.Context, messageID string) error
	GetDeliveryMetrics(ctx context.Context, timeRange TimeRange) (*DeliveryMetrics, error)
}

type TemplateUsecase interface {
	CreateTemplate(ctx context.Context, template *Template) error
	UpdateTemplate(ctx context.Context, id int64, template *Template) error
	GetTemplate(ctx context.Context, id int64) (*Template, error)
	RollbackTemplate(ctx context.Context, name string, channel NotificationChannel, version int) error
	ValidateTemplate(ctx context.Context, template *Template) error
}

// Request/Response models
type SendNotificationRequest struct {
	MessageID   string                 `json:"message_id" validate:"required"`
	Channel     NotificationChannel    `json:"channel" validate:"required"`
	RecipientID string                 `json:"recipient_id" validate:"required"`
	TemplateID  string                 `json:"template_id" validate:"required"`
	Variables   map[string]interface{} `json:"variables"`
	Priority    MessagePriority        `json:"priority"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
}

type SendNotificationResponse struct {
	MessageID         string     `json:"message_id"`
	Status            string     `json:"status"`
	ProviderID        string     `json:"provider_id"`
	EstimatedDelivery *time.Time `json:"estimated_delivery,omitempty"`
	TrackingURL       *string    `json:"tracking_url,omitempty"`
}

type DeliveryStatusResponse struct {
	MessageID    string         `json:"message_id"`
	Status       DeliveryStatus `json:"status"`
	Channel      string         `json:"channel"`
	ProviderID   *string        `json:"provider_id,omitempty"`
	AttemptCount int            `json:"attempt_count"`
	LastAttempt  *time.Time     `json:"last_attempt,omitempty"`
	DeliveredAt  *time.Time     `json:"delivered_at,omitempty"`
	ErrorMessage *string        `json:"error_message,omitempty"`
}

type DeliveryMetrics struct {
	TotalMessages  int64                         `json:"total_messages"`
	SuccessRate    float64                       `json:"success_rate"`
	ByChannel      map[NotificationChannel]int64 `json:"by_channel"`
	ByProvider     map[string]int64              `json:"by_provider"`
	ByStatus       map[DeliveryStatus]int64      `json:"by_status"`
	AverageLatency time.Duration                 `json:"average_latency"`
	TimeRange      TimeRange                     `json:"time_range"`
}

type TimeRange struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

// MessageStats represents message statistics
type MessageStats struct {
	Total     int64 `json:"total" db:"total"`
	Delivered int64 `json:"delivered" db:"delivered"`
	Failed    int64 `json:"failed" db:"failed"`
	Pending   int64 `json:"pending" db:"pending"`
	Sent      int64 `json:"sent" db:"sent"`
}
