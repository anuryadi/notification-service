package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/pkg/errors"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// NotificationRepository handles notification data persistence
type NotificationRepository struct {
	db     *sqlx.DB
	logger *zap.Logger
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *sqlx.DB, logger *zap.Logger) *NotificationRepository {
	return &NotificationRepository{
		db:     db,
		logger: logger,
	}
}

// CreateMessage creates a new message record
func (nr *NotificationRepository) CreateMessage(ctx context.Context, message *domain.Message) error {
	query := `
		INSERT INTO messages (
			id, external_id, channel, recipient_id, recipient_address, 
			content, template_id, priority, status, scheduled_at, 
			expires_at, created_at, updated_at
		) VALUES (
			:id, :external_id, :channel, :recipient_id, :recipient_address,
			:content, :template_id, :priority, :status, :scheduled_at,
			:expires_at, :created_at, :updated_at
		)`

	_, err := nr.db.NamedExecContext(ctx, query, map[string]interface{}{
		"id":                message.ID,
		"external_id":       message.ExternalID,
		"channel":           message.Channel,
		"recipient_id":      message.Recipient.ID,
		"recipient_address": message.Recipient.Address,
		"content":           message.Content,
		"template_id":       message.TemplateID,
		"priority":          message.Priority,
		"status":            message.Status,
		"scheduled_at":      message.ScheduledAt,
		"expires_at":        message.ExpiresAt,
		"created_at":        message.CreatedAt,
		"updated_at":        message.UpdatedAt,
	})

	if err != nil {
		nr.logger.Error("Failed to create message",
			zap.String("message_id", message.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create message: %w", err)
	}

	return nil
}

// GetMessage retrieves a message by ID
func (nr *NotificationRepository) GetMessage(ctx context.Context, messageID string) (*domain.Message, error) {
	query := `
		SELECT id, external_id, channel, recipient_id, recipient_address,
			   content, template_id, priority, status, scheduled_at,
			   expires_at, created_at, updated_at
		FROM messages 
		WHERE id = $1`

	var message domain.Message
	var recipient domain.Recipient

	err := nr.db.GetContext(ctx, &struct {
		ID               string                     `db:"id"`
		ExternalID       string                     `db:"external_id"`
		Channel          domain.NotificationChannel `db:"channel"`
		RecipientID      string                     `db:"recipient_id"`
		RecipientAddress string                     `db:"recipient_address"`
		Content          map[string]interface{}     `db:"content"`
		TemplateID       *string                    `db:"template_id"`
		Priority         domain.MessagePriority     `db:"priority"`
		Status           domain.DeliveryStatus      `db:"status"`
		ScheduledAt      *time.Time                 `db:"scheduled_at"`
		ExpiresAt        *time.Time                 `db:"expires_at"`
		CreatedAt        time.Time                  `db:"created_at"`
		UpdatedAt        time.Time                  `db:"updated_at"`
	}{
		ID:               message.ID,
		ExternalID:       message.ExternalID,
		Channel:          message.Channel,
		RecipientID:      recipient.ID,
		RecipientAddress: recipient.Address,
		Content:          message.Content,
		TemplateID:       message.TemplateID,
		Priority:         message.Priority,
		Status:           message.Status,
		ScheduledAt:      message.ScheduledAt,
		ExpiresAt:        message.ExpiresAt,
		CreatedAt:        message.CreatedAt,
		UpdatedAt:        message.UpdatedAt,
	}, query, messageID)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.NewMessageNotFoundError(messageID)
		}
		nr.logger.Error("Failed to get message",
			zap.String("message_id", messageID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	message.Recipient = recipient
	return &message, nil
}

// UpdateMessageStatus updates the status of a message
func (nr *NotificationRepository) UpdateMessageStatus(ctx context.Context, messageID string, status domain.DeliveryStatus) error {
	query := `
		UPDATE messages 
		SET status = $1, updated_at = $2
		WHERE id = $3`

	result, err := nr.db.ExecContext(ctx, query, status, time.Now(), messageID)
	if err != nil {
		nr.logger.Error("Failed to update message status",
			zap.String("message_id", messageID),
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update message status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return errors.NewMessageNotFoundError(messageID)
	}

	return nil
}

// CreateDeliveryAttempt creates a new delivery attempt record
func (nr *NotificationRepository) CreateDeliveryAttempt(ctx context.Context, attempt *domain.DeliveryAttempt) error {
	query := `
		INSERT INTO delivery_attempts (
			id, message_id, provider_id, provider_message_id, status,
			attempted_at, delivered_at, error_message, response_data,
			created_at, updated_at
		) VALUES (
			:id, :message_id, :provider_id, :provider_message_id, :status,
			:attempted_at, :delivered_at, :error_message, :response_data,
			:created_at, :updated_at
		)`

	_, err := nr.db.NamedExecContext(ctx, query, map[string]interface{}{
		"id":                  attempt.ID,
		"message_id":          attempt.MessageID,
		"provider_id":         attempt.ProviderID,
		"provider_message_id": attempt.ProviderMessageID,
		"status":              attempt.Status,
		"attempted_at":        attempt.AttemptedAt,
		"delivered_at":        attempt.DeliveredAt,
		"error_message":       attempt.ErrorMessage,
		"response_data":       attempt.ResponseData,
		"created_at":          attempt.CreatedAt,
		"updated_at":          attempt.UpdatedAt,
	})

	if err != nil {
		nr.logger.Error("Failed to create delivery attempt",
			zap.String("attempt_id", attempt.ID),
			zap.String("message_id", attempt.MessageID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create delivery attempt: %w", err)
	}

	return nil
}

// GetDeliveryAttempts retrieves all delivery attempts for a message
func (nr *NotificationRepository) GetDeliveryAttempts(ctx context.Context, messageID string) ([]*domain.DeliveryAttempt, error) {
	query := `
		SELECT id, message_id, provider_id, provider_message_id, status,
			   attempted_at, delivered_at, error_message, response_data,
			   created_at, updated_at
		FROM delivery_attempts 
		WHERE message_id = $1
		ORDER BY attempted_at DESC`

	var attempts []*domain.DeliveryAttempt
	err := nr.db.SelectContext(ctx, &attempts, query, messageID)
	if err != nil {
		nr.logger.Error("Failed to get delivery attempts",
			zap.String("message_id", messageID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get delivery attempts: %w", err)
	}

	return attempts, nil
}

// GetMessagesByStatus retrieves messages by status with pagination
func (nr *NotificationRepository) GetMessagesByStatus(ctx context.Context, status domain.DeliveryStatus, limit, offset int) ([]*domain.Message, error) {
	query := `
		SELECT id, external_id, channel, recipient_id, recipient_address,
			   content, template_id, priority, status, scheduled_at,
			   expires_at, created_at, updated_at
		FROM messages 
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := nr.db.QueryContext(ctx, query, status, limit, offset)
	if err != nil {
		nr.logger.Error("Failed to get messages by status",
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get messages by status: %w", err)
	}
	defer rows.Close()

	var messages []*domain.Message
	for rows.Next() {
		var message domain.Message
		var recipient domain.Recipient

		err := rows.Scan(
			&message.ID, &message.ExternalID, &message.Channel,
			&recipient.ID, &recipient.Address, &message.Content,
			&message.TemplateID, &message.Priority, &message.Status,
			&message.ScheduledAt, &message.ExpiresAt,
			&message.CreatedAt, &message.UpdatedAt,
		)
		if err != nil {
			nr.logger.Error("Failed to scan message row", zap.Error(err))
			return nil, fmt.Errorf("failed to scan message row: %w", err)
		}

		message.Recipient = recipient
		messages = append(messages, &message)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating message rows: %w", err)
	}

	return messages, nil
}

// GetPendingMessages retrieves messages that are ready to be processed
func (nr *NotificationRepository) GetPendingMessages(ctx context.Context, limit int) ([]*domain.Message, error) {
	query := `
		SELECT id, external_id, channel, recipient_id, recipient_address,
			   content, template_id, priority, status, scheduled_at,
			   expires_at, created_at, updated_at
		FROM messages 
		WHERE status IN ('pending', 'queued') 
		  AND (scheduled_at IS NULL OR scheduled_at <= $1)
		  AND (expires_at IS NULL OR expires_at > $1)
		ORDER BY priority DESC, created_at ASC
		LIMIT $2`

	now := time.Now()
	rows, err := nr.db.QueryContext(ctx, query, now, limit)
	if err != nil {
		nr.logger.Error("Failed to get pending messages", zap.Error(err))
		return nil, fmt.Errorf("failed to get pending messages: %w", err)
	}
	defer rows.Close()

	var messages []*domain.Message
	for rows.Next() {
		var message domain.Message
		var recipient domain.Recipient

		err := rows.Scan(
			&message.ID, &message.ExternalID, &message.Channel,
			&recipient.ID, &recipient.Address, &message.Content,
			&message.TemplateID, &message.Priority, &message.Status,
			&message.ScheduledAt, &message.ExpiresAt,
			&message.CreatedAt, &message.UpdatedAt,
		)
		if err != nil {
			nr.logger.Error("Failed to scan pending message row", zap.Error(err))
			return nil, fmt.Errorf("failed to scan pending message row: %w", err)
		}

		message.Recipient = recipient
		messages = append(messages, &message)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating pending message rows: %w", err)
	}

	return messages, nil
}

// GetMessageStats retrieves message statistics
func (nr *NotificationRepository) GetMessageStats(ctx context.Context, from, to time.Time) (*domain.MessageStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN status = 'delivered' THEN 1 END) as delivered,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) as pending,
			COUNT(CASE WHEN status = 'sent' THEN 1 END) as sent
		FROM messages 
		WHERE created_at >= $1 AND created_at <= $2`

	var stats domain.MessageStats
	err := nr.db.GetContext(ctx, &stats, query, from, to)
	if err != nil {
		nr.logger.Error("Failed to get message stats",
			zap.Time("from", from),
			zap.Time("to", to),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get message stats: %w", err)
	}

	return &stats, nil
}

// DeleteExpiredMessages deletes messages that have expired
func (nr *NotificationRepository) DeleteExpiredMessages(ctx context.Context, batchSize int) (int64, error) {
	query := `
		DELETE FROM messages 
		WHERE expires_at IS NOT NULL 
		  AND expires_at < $1
		  AND id IN (
			  SELECT id FROM messages 
			  WHERE expires_at IS NOT NULL 
			    AND expires_at < $1
			  LIMIT $2
		  )`

	result, err := nr.db.ExecContext(ctx, query, time.Now(), batchSize)
	if err != nil {
		nr.logger.Error("Failed to delete expired messages", zap.Error(err))
		return 0, fmt.Errorf("failed to delete expired messages: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		nr.logger.Info("Deleted expired messages",
			zap.Int64("count", rowsAffected),
		)
	}

	return rowsAffected, nil
}

// GetMessagesByRecipient retrieves messages for a specific recipient
func (nr *NotificationRepository) GetMessagesByRecipient(ctx context.Context, recipientID string, limit, offset int) ([]*domain.Message, error) {
	query := `
		SELECT id, external_id, channel, recipient_id, recipient_address,
			   content, template_id, priority, status, scheduled_at,
			   expires_at, created_at, updated_at
		FROM messages 
		WHERE recipient_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := nr.db.QueryContext(ctx, query, recipientID, limit, offset)
	if err != nil {
		nr.logger.Error("Failed to get messages by recipient",
			zap.String("recipient_id", recipientID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get messages by recipient: %w", err)
	}
	defer rows.Close()

	var messages []*domain.Message
	for rows.Next() {
		var message domain.Message
		var recipient domain.Recipient

		err := rows.Scan(
			&message.ID, &message.ExternalID, &message.Channel,
			&recipient.ID, &recipient.Address, &message.Content,
			&message.TemplateID, &message.Priority, &message.Status,
			&message.ScheduledAt, &message.ExpiresAt,
			&message.CreatedAt, &message.UpdatedAt,
		)
		if err != nil {
			nr.logger.Error("Failed to scan message row", zap.Error(err))
			return nil, fmt.Errorf("failed to scan message row: %w", err)
		}

		message.Recipient = recipient
		messages = append(messages, &message)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating message rows: %w", err)
	}

	return messages, nil
}
