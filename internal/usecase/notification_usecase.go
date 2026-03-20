package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/internal/provider"
	"github.com/anuryadi/notification-service/internal/queue"
	"github.com/anuryadi/notification-service/internal/repository"
	"github.com/anuryadi/notification-service/pkg/errors"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// NotificationUsecase implements notification business logic
type NotificationUsecase struct {
	notificationRepo *repository.NotificationRepository
	providerManager  *provider.ProviderManager
	messageQueue     *queue.RedisMessageQueue
	logger           *zap.Logger
}

// SendNotificationRequest represents a request to send a notification
type SendNotificationRequest struct {
	ExternalID  string                     `json:"external_id,omitempty"`
	Channel     domain.NotificationChannel `json:"channel"`
	Recipient   domain.Recipient           `json:"recipient"`
	Content     map[string]interface{}     `json:"content"`
	TemplateID  *string                    `json:"template_id,omitempty"`
	Priority    domain.MessagePriority     `json:"priority,omitempty"`
	ScheduledAt *time.Time                 `json:"scheduled_at,omitempty"`
	ExpiresAt   *time.Time                 `json:"expires_at,omitempty"`
}

// SendNotificationResponse represents the response from sending a notification
type SendNotificationResponse struct {
	MessageID   string                `json:"message_id"`
	ExternalID  string                `json:"external_id,omitempty"`
	Status      domain.DeliveryStatus `json:"status"`
	ScheduledAt *time.Time            `json:"scheduled_at,omitempty"`
	CreatedAt   time.Time             `json:"created_at"`
}

// DeliveryStatusResponse represents the delivery status of a message
type DeliveryStatusResponse struct {
	MessageID        string                     `json:"message_id"`
	ExternalID       string                     `json:"external_id,omitempty"`
	Status           domain.DeliveryStatus      `json:"status"`
	Channel          domain.NotificationChannel `json:"channel"`
	Recipient        domain.Recipient           `json:"recipient"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
	DeliveryAttempts []*domain.DeliveryAttempt  `json:"delivery_attempts,omitempty"`
}

// NewNotificationUsecase creates a new notification usecase
func NewNotificationUsecase(
	notificationRepo *repository.NotificationRepository,
	providerManager *provider.ProviderManager,
	messageQueue *queue.RedisMessageQueue,
	logger *zap.Logger,
) *NotificationUsecase {
	return &NotificationUsecase{
		notificationRepo: notificationRepo,
		providerManager:  providerManager,
		messageQueue:     messageQueue,
		logger:           logger,
	}
}

// SendNotification sends a notification message
func (nu *NotificationUsecase) SendNotification(ctx context.Context, request *SendNotificationRequest) (*SendNotificationResponse, error) {
	// Validate request
	if err := nu.validateSendRequest(request); err != nil {
		return nil, err
	}

	// Create message
	message := &domain.Message{
		ID:          uuid.New().String(),
		ExternalID:  request.ExternalID,
		Channel:     request.Channel,
		Recipient:   request.Recipient,
		Content:     request.Content,
		TemplateID:  request.TemplateID,
		Priority:    request.Priority,
		Status:      domain.DeliveryStatusPending,
		ScheduledAt: request.ScheduledAt,
		ExpiresAt:   request.ExpiresAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Set default priority if not specified
	if message.Priority == "" {
		message.Priority = domain.PriorityNormal
	}

	// Store message in database
	if err := nu.notificationRepo.CreateMessage(ctx, message); err != nil {
		nu.logger.Error("Failed to create message",
			zap.String("message_id", message.ID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Determine if message should be sent immediately or scheduled
	if message.ScheduledAt == nil || message.ScheduledAt.Before(time.Now().Add(time.Minute)) {
		// Send immediately via queue
		if err := nu.enqueueMessage(ctx, message); err != nil {
			nu.logger.Error("Failed to enqueue message",
				zap.String("message_id", message.ID),
				zap.Error(err),
			)
			// Update status to failed
			nu.notificationRepo.UpdateMessageStatus(ctx, message.ID, domain.DeliveryStatusFailed)
			return nil, fmt.Errorf("failed to enqueue message: %w", err)
		}
		message.Status = domain.DeliveryStatusQueued
	} else {
		// Schedule for later processing
		message.Status = domain.DeliveryStatusPending
	}

	// Update message status
	if err := nu.notificationRepo.UpdateMessageStatus(ctx, message.ID, message.Status); err != nil {
		nu.logger.Warn("Failed to update message status after creation",
			zap.String("message_id", message.ID),
			zap.String("status", string(message.Status)),
			zap.Error(err),
		)
	}

	nu.logger.Info("Notification created",
		zap.String("message_id", message.ID),
		zap.String("external_id", message.ExternalID),
		zap.String("channel", string(message.Channel)),
		zap.String("status", string(message.Status)),
	)

	return &SendNotificationResponse{
		MessageID:   message.ID,
		ExternalID:  message.ExternalID,
		Status:      message.Status,
		ScheduledAt: message.ScheduledAt,
		CreatedAt:   message.CreatedAt,
	}, nil
}

// GetDeliveryStatus retrieves the delivery status of a message
func (nu *NotificationUsecase) GetDeliveryStatus(ctx context.Context, messageID string) (*DeliveryStatusResponse, error) {
	// Get message from database
	message, err := nu.notificationRepo.GetMessage(ctx, messageID)
	if err != nil {
		return nil, err
	}

	// Get delivery attempts
	attempts, err := nu.notificationRepo.GetDeliveryAttempts(ctx, messageID)
	if err != nil {
		nu.logger.Warn("Failed to get delivery attempts",
			zap.String("message_id", messageID),
			zap.Error(err),
		)
		// Continue without attempts if we can't retrieve them
		attempts = nil
	}

	return &DeliveryStatusResponse{
		MessageID:        message.ID,
		ExternalID:       message.ExternalID,
		Status:           message.Status,
		Channel:          message.Channel,
		Recipient:        message.Recipient,
		CreatedAt:        message.CreatedAt,
		UpdatedAt:        message.UpdatedAt,
		DeliveryAttempts: attempts,
	}, nil
}

// RetryFailedMessage retries a failed message
func (nu *NotificationUsecase) RetryFailedMessage(ctx context.Context, messageID string) error {
	// Get message from database
	message, err := nu.notificationRepo.GetMessage(ctx, messageID)
	if err != nil {
		return err
	}

	// Check if message can be retried
	if message.Status != domain.DeliveryStatusFailed {
		return errors.NewProviderConfigError(fmt.Sprintf("message %s is not in failed status", messageID))
	}

	// Check if message has expired
	if message.ExpiresAt != nil && message.ExpiresAt.Before(time.Now()) {
		return errors.NewMessageExpiredError(messageID, *message.ExpiresAt)
	}

	// Reset message status and enqueue
	message.Status = domain.DeliveryStatusPending
	message.UpdatedAt = time.Now()

	if err := nu.notificationRepo.UpdateMessageStatus(ctx, messageID, message.Status); err != nil {
		return fmt.Errorf("failed to update message status: %w", err)
	}

	if err := nu.enqueueMessage(ctx, message); err != nil {
		// Revert status back to failed
		nu.notificationRepo.UpdateMessageStatus(ctx, messageID, domain.DeliveryStatusFailed)
		return fmt.Errorf("failed to enqueue message for retry: %w", err)
	}

	// Update status to queued
	if err := nu.notificationRepo.UpdateMessageStatus(ctx, messageID, domain.DeliveryStatusQueued); err != nil {
		nu.logger.Warn("Failed to update message status to queued",
			zap.String("message_id", messageID),
			zap.Error(err),
		)
	}

	nu.logger.Info("Message retry initiated",
		zap.String("message_id", messageID),
	)

	return nil
}

// GetMessagesByRecipient retrieves messages for a specific recipient
func (nu *NotificationUsecase) GetMessagesByRecipient(ctx context.Context, recipientID string, limit, offset int) ([]*DeliveryStatusResponse, error) {
	messages, err := nu.notificationRepo.GetMessagesByRecipient(ctx, recipientID, limit, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]*DeliveryStatusResponse, len(messages))
	for i, message := range messages {
		responses[i] = &DeliveryStatusResponse{
			MessageID:  message.ID,
			ExternalID: message.ExternalID,
			Status:     message.Status,
			Channel:    message.Channel,
			Recipient:  message.Recipient,
			CreatedAt:  message.CreatedAt,
			UpdatedAt:  message.UpdatedAt,
		}
	}

	return responses, nil
}

// GetMessageStats retrieves message statistics
func (nu *NotificationUsecase) GetMessageStats(ctx context.Context, from, to time.Time) (*domain.MessageStats, error) {
	return nu.notificationRepo.GetMessageStats(ctx, from, to)
}

// ProcessPendingMessages processes messages that are ready to be sent
func (nu *NotificationUsecase) ProcessPendingMessages(ctx context.Context, batchSize int) error {
	messages, err := nu.notificationRepo.GetPendingMessages(ctx, batchSize)
	if err != nil {
		return fmt.Errorf("failed to get pending messages: %w", err)
	}

	if len(messages) == 0 {
		return nil
	}

	nu.logger.Info("Processing pending messages",
		zap.Int("count", len(messages)),
	)

	for _, message := range messages {
		if err := nu.enqueueMessage(ctx, message); err != nil {
			nu.logger.Error("Failed to enqueue pending message",
				zap.String("message_id", message.ID),
				zap.Error(err),
			)
			// Update status to failed
			nu.notificationRepo.UpdateMessageStatus(ctx, message.ID, domain.DeliveryStatusFailed)
			continue
		}

		// Update status to queued
		if err := nu.notificationRepo.UpdateMessageStatus(ctx, message.ID, domain.DeliveryStatusQueued); err != nil {
			nu.logger.Warn("Failed to update message status to queued",
				zap.String("message_id", message.ID),
				zap.Error(err),
			)
		}
	}

	return nil
}

// CleanupExpiredMessages removes expired messages from the database
func (nu *NotificationUsecase) CleanupExpiredMessages(ctx context.Context, batchSize int) (int64, error) {
	return nu.notificationRepo.DeleteExpiredMessages(ctx, batchSize)
}

// validateSendRequest validates the send notification request
func (nu *NotificationUsecase) validateSendRequest(request *SendNotificationRequest) error {
	if request.Channel == "" {
		return errors.NewProviderConfigError("channel is required")
	}

	if request.Recipient.ID == "" {
		return errors.NewProviderConfigError("recipient ID is required")
	}

	if request.Recipient.Address == "" {
		return errors.NewProviderConfigError("recipient address is required")
	}

	if request.Content == nil || len(request.Content) == 0 {
		return errors.NewProviderConfigError("content is required")
	}

	// Validate expiration time
	if request.ExpiresAt != nil && request.ExpiresAt.Before(time.Now()) {
		return errors.NewProviderConfigError("expiration time cannot be in the past")
	}

	// Validate scheduled time
	if request.ScheduledAt != nil && request.ExpiresAt != nil && request.ScheduledAt.After(*request.ExpiresAt) {
		return errors.NewProviderConfigError("scheduled time cannot be after expiration time")
	}

	return nil
}

// enqueueMessage adds a message to the processing queue
func (nu *NotificationUsecase) enqueueMessage(ctx context.Context, message *domain.Message) error {
	queueMessage := &queue.QueueMessage{
		ID:       message.ID,
		Priority: message.Priority,
		Payload: map[string]interface{}{
			"message_id": message.ID,
			"channel":    message.Channel,
			"recipient":  message.Recipient,
			"content":    message.Content,
		},
		CreatedAt: time.Now(),
	}

	return nu.messageQueue.Enqueue(ctx, queueMessage)
}
