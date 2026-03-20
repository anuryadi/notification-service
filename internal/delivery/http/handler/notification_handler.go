package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/anuryadi/notification-service/internal/delivery/http/dto"
	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/internal/usecase"
	"github.com/anuryadi/notification-service/pkg/errors"
	"github.com/anuryadi/notification-service/pkg/response"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// NotificationHandler handles notification-related HTTP requests
type NotificationHandler struct {
	notificationUsecase *usecase.NotificationUsecase
	logger              *zap.Logger
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(notificationUsecase *usecase.NotificationUsecase, logger *zap.Logger) *NotificationHandler {
	return &NotificationHandler{
		notificationUsecase: notificationUsecase,
		logger:              logger,
	}
}

// SendNotification handles POST /api/v1/notifications
func (nh *NotificationHandler) SendNotification(c echo.Context) error {
	var request usecase.SendNotificationRequest

	if err := c.Bind(&request); err != nil {
		nh.logger.Warn("Invalid request body", zap.Error(err))
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
	}

	// Validate request
	if err := c.Validate(&request); err != nil {
		nh.logger.Warn("Request validation failed", zap.Error(err))
		return response.ErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
	}

	// Send notification
	result, err := nh.notificationUsecase.SendNotification(c.Request().Context(), &request)
	if err != nil {
		nh.logger.Error("Failed to send notification", zap.Error(err))

		// Handle specific error types
		if notifErr := errors.GetNotificationError(err); notifErr != nil {
			return response.ErrorResponse(c, notifErr.StatusCode, notifErr.Message, notifErr.Details)
		}

		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to send notification", nil)
	}

	nh.logger.Info("Notification sent successfully",
		zap.String("message_id", result.MessageID),
		zap.String("external_id", result.ExternalID),
	)

	return response.SuccessResponse(c, http.StatusCreated, "Notification sent successfully", result)
}

// GetDeliveryStatus handles GET /api/v1/notifications/:id/status
func (nh *NotificationHandler) GetDeliveryStatus(c echo.Context) error {
	messageID := c.Param("id")
	if messageID == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Message ID is required", nil)
	}

	status, err := nh.notificationUsecase.GetDeliveryStatus(c.Request().Context(), messageID)
	if err != nil {
		nh.logger.Error("Failed to get delivery status",
			zap.String("message_id", messageID),
			zap.Error(err),
		)

		// Handle specific error types
		if notifErr := errors.GetNotificationError(err); notifErr != nil {
			return response.ErrorResponse(c, notifErr.StatusCode, notifErr.Message, notifErr.Details)
		}

		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get delivery status", nil)
	}

	return response.SuccessResponse(c, http.StatusOK, "Delivery status retrieved successfully", status)
}

// RetryMessage handles POST /api/v1/notifications/:id/retry
func (nh *NotificationHandler) RetryMessage(c echo.Context) error {
	messageID := c.Param("id")
	if messageID == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Message ID is required", nil)
	}

	err := nh.notificationUsecase.RetryFailedMessage(c.Request().Context(), messageID)
	if err != nil {
		nh.logger.Error("Failed to retry message",
			zap.String("message_id", messageID),
			zap.Error(err),
		)

		// Handle specific error types
		if notifErr := errors.GetNotificationError(err); notifErr != nil {
			return response.ErrorResponse(c, notifErr.StatusCode, notifErr.Message, notifErr.Details)
		}

		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to retry message", nil)
	}

	nh.logger.Info("Message retry initiated",
		zap.String("message_id", messageID),
	)

	return response.SuccessResponse(c, http.StatusOK, "Message retry initiated successfully", map[string]string{
		"message_id": messageID,
		"status":     "retry_initiated",
	})
}

// GetMessagesByRecipient handles GET /api/v1/notifications/recipient/:id
func (nh *NotificationHandler) GetMessagesByRecipient(c echo.Context) error {
	recipientID := c.Param("id")
	if recipientID == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Recipient ID is required", nil)
	}

	// Parse pagination parameters
	limit, err := strconv.Atoi(c.QueryParam("limit"))
	if err != nil || limit <= 0 {
		limit = 20 // Default limit
	}
	if limit > 100 {
		limit = 100 // Max limit
	}

	offset, err := strconv.Atoi(c.QueryParam("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	messages, err := nh.notificationUsecase.GetMessagesByRecipient(c.Request().Context(), recipientID, limit, offset)
	if err != nil {
		nh.logger.Error("Failed to get messages by recipient",
			zap.String("recipient_id", recipientID),
			zap.Error(err),
		)
		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get messages", nil)
	}

	// Create paginated response
	paginatedResponse := map[string]interface{}{
		"messages": messages,
		"pagination": map[string]interface{}{
			"limit":  limit,
			"offset": offset,
			"count":  len(messages),
		},
	}

	return response.SuccessResponse(c, http.StatusOK, "Messages retrieved successfully", paginatedResponse)
}

// GetMessageStats handles GET /api/v1/notifications/stats
func (nh *NotificationHandler) GetMessageStats(c echo.Context) error {
	// Parse time range parameters
	fromStr := c.QueryParam("from")
	toStr := c.QueryParam("to")

	var from, to time.Time
	var err error

	if fromStr != "" {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return response.ErrorResponse(c, http.StatusBadRequest, "Invalid 'from' time format. Use RFC3339 format.", nil)
		}
	} else {
		// Default to last 24 hours
		from = time.Now().Add(-24 * time.Hour)
	}

	if toStr != "" {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			return response.ErrorResponse(c, http.StatusBadRequest, "Invalid 'to' time format. Use RFC3339 format.", nil)
		}
	} else {
		to = time.Now()
	}

	// Validate time range
	if from.After(to) {
		return response.ErrorResponse(c, http.StatusBadRequest, "'from' time cannot be after 'to' time", nil)
	}

	stats, err := nh.notificationUsecase.GetMessageStats(c.Request().Context(), from, to)
	if err != nil {
		nh.logger.Error("Failed to get message stats",
			zap.Time("from", from),
			zap.Time("to", to),
			zap.Error(err),
		)
		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get message statistics", nil)
	}

	// Add time range to response
	statsResponse := map[string]interface{}{
		"stats": stats,
		"time_range": map[string]interface{}{
			"from": from.Format(time.RFC3339),
			"to":   to.Format(time.RFC3339),
		},
	}

	return response.SuccessResponse(c, http.StatusOK, "Message statistics retrieved successfully", statsResponse)
}

// GetProviderHealth handles GET /api/v1/notifications/providers/health
func (nh *NotificationHandler) GetProviderHealth(c echo.Context) error {
	// This would require access to provider manager
	// For now, return a placeholder response
	healthResponse := map[string]interface{}{
		"status": "healthy",
		"providers": map[string]interface{}{
			"email": "healthy",
			"sms":   "healthy",
			"push":  "healthy",
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	return response.SuccessResponse(c, http.StatusOK, "Provider health status retrieved successfully", healthResponse)
}

// WebhookHandler handles provider webhooks for delivery status updates
func (nh *NotificationHandler) WebhookHandler(c echo.Context) error {
	providerID := c.Param("provider_id")
	if providerID == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Provider ID is required", nil)
	}

	// Parse webhook payload
	var payload map[string]interface{}
	if err := c.Bind(&payload); err != nil {
		nh.logger.Warn("Invalid webhook payload",
			zap.String("provider_id", providerID),
			zap.Error(err),
		)
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid webhook payload", err)
	}

	nh.logger.Info("Webhook received",
		zap.String("provider_id", providerID),
		zap.Any("payload", payload),
	)

	// TODO: Process webhook payload and update message status
	// This would involve:
	// 1. Validating webhook signature
	// 2. Parsing provider-specific payload format
	// 3. Updating message status in database
	// 4. Creating delivery attempt record

	return response.SuccessResponse(c, http.StatusOK, "Webhook processed successfully", map[string]string{
		"status": "processed",
	})
}

// BatchSendNotifications handles POST /api/v1/notifications/batch
func (nh *NotificationHandler) BatchSendNotifications(c echo.Context) error {
	var batchRequest struct {
		Notifications []usecase.SendNotificationRequest `json:"notifications"`
	}

	if err := c.Bind(&batchRequest); err != nil {
		nh.logger.Warn("Invalid batch request body", zap.Error(err))
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
	}

	if len(batchRequest.Notifications) == 0 {
		return response.ErrorResponse(c, http.StatusBadRequest, "At least one notification is required", nil)
	}

	if len(batchRequest.Notifications) > 100 {
		return response.ErrorResponse(c, http.StatusBadRequest, "Maximum 100 notifications per batch", nil)
	}

	// Process each notification
	results := make([]interface{}, len(batchRequest.Notifications))
	successCount := 0
	failureCount := 0

	for i, request := range batchRequest.Notifications {
		result, err := nh.notificationUsecase.SendNotification(c.Request().Context(), &request)
		if err != nil {
			nh.logger.Error("Failed to send notification in batch",
				zap.Int("index", i),
				zap.Error(err),
			)

			results[i] = map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			}
			failureCount++
		} else {
			results[i] = map[string]interface{}{
				"success":    true,
				"message_id": result.MessageID,
				"status":     result.Status,
			}
			successCount++
		}
	}

	batchResponse := map[string]interface{}{
		"results": results,
		"summary": map[string]interface{}{
			"total":    len(batchRequest.Notifications),
			"success":  successCount,
			"failures": failureCount,
		},
	}

	statusCode := http.StatusOK
	if failureCount > 0 && successCount == 0 {
		statusCode = http.StatusBadRequest
	} else if failureCount > 0 {
		statusCode = http.StatusMultiStatus
	}

	return response.SuccessResponse(c, statusCode, "Batch notifications processed", batchResponse)
}
