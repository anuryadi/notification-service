package sms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/internal/provider"
	"github.com/anuryadi/notification-service/pkg/circuitbreaker"
	"github.com/anuryadi/notification-service/pkg/errors"
	"go.uber.org/zap"
)

// SMSProvider implements SMS delivery using Twilio or similar providers
type SMSProvider struct {
	*provider.BaseProvider
	config SMSConfig
	client HTTPClient
}

// SMSConfig holds SMS provider configuration
type SMSConfig struct {
	AccountSID  string            `json:"account_sid"`
	AuthToken   string            `json:"auth_token"`
	APIEndpoint string            `json:"api_endpoint"`
	FromNumber  string            `json:"from_number"`
	Headers     map[string]string `json:"headers,omitempty"`
	Timeout     time.Duration     `json:"timeout"`
}

// HTTPClient interface for HTTP operations (allows mocking)
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// SMSRequest represents an SMS send request
type SMSRequest struct {
	To   string `json:"to"`
	From string `json:"from"`
	Body string `json:"body"`
}

// SMSResponse represents the provider's response
type SMSResponse struct {
	SID          string `json:"sid"`
	Status       string `json:"status"`
	To           string `json:"to"`
	From         string `json:"from"`
	Body         string `json:"body"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// Phone number validation regex
var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)

// NewSMSProvider creates a new SMS provider
func NewSMSProvider(
	providerConfig domain.ProviderConfig,
	smsConfig SMSConfig,
	cb *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
	client HTTPClient,
) (*SMSProvider, error) {
	baseProvider := provider.NewBaseProvider(providerConfig, cb, logger)

	// Validate SMS-specific configuration
	if smsConfig.AccountSID == "" {
		return nil, errors.NewProviderConfigError("SMS account SID is required")
	}
	if smsConfig.AuthToken == "" {
		return nil, errors.NewProviderConfigError("SMS auth token is required")
	}
	if smsConfig.APIEndpoint == "" {
		return nil, errors.NewProviderConfigError("SMS API endpoint is required")
	}
	if smsConfig.FromNumber == "" {
		return nil, errors.NewProviderConfigError("SMS from number is required")
	}
	if !phoneRegex.MatchString(smsConfig.FromNumber) {
		return nil, errors.NewProviderConfigError("invalid SMS from number format")
	}
	if smsConfig.Timeout == 0 {
		smsConfig.Timeout = 30 * time.Second
	}

	return &SMSProvider{
		BaseProvider: baseProvider,
		config:       smsConfig,
		client:       client,
	}, nil
}

// SendMessage implements the Provider interface for SMS delivery
func (sp *SMSProvider) SendMessage(ctx context.Context, message *domain.Message) (*domain.ProviderResponse, error) {
	// Convert domain message to SMS request
	smsReq, err := sp.convertToSMSRequest(message)
	if err != nil {
		return nil, errors.NewProviderConfigError(fmt.Sprintf("failed to convert message: %v", err))
	}

	// Execute with resilience patterns
	return sp.ExecuteWithResilience(ctx, func() (*domain.ProviderResponse, error) {
		return sp.sendSMS(ctx, smsReq)
	})
}

// sendSMS performs the actual SMS sending
func (sp *SMSProvider) sendSMS(ctx context.Context, smsReq *SMSRequest) (*domain.ProviderResponse, error) {
	// Create HTTP request
	req, err := sp.createHTTPRequest(ctx, smsReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Execute HTTP request
	resp, err := sp.client.Do(req)
	if err != nil {
		return nil, errors.NewProviderTimeoutError(sp.GetProviderInfo().ID, sp.config.Timeout)
	}
	defer resp.Body.Close()

	// Parse response
	return sp.parseResponse(resp)
}

// convertToSMSRequest converts domain message to SMS request
func (sp *SMSProvider) convertToSMSRequest(message *domain.Message) (*SMSRequest, error) {
	// Validate and format phone number
	phoneNumber, err := sp.validatePhoneNumber(message.Recipient.Address)
	if err != nil {
		return nil, fmt.Errorf("invalid phone number: %w", err)
	}

	// Extract message body
	body, err := sp.extractMessageBody(message.Content)
	if err != nil {
		return nil, fmt.Errorf("invalid message content: %w", err)
	}

	return &SMSRequest{
		To:   phoneNumber,
		From: sp.config.FromNumber,
		Body: body,
	}, nil
}

// validatePhoneNumber validates and formats phone number
func (sp *SMSProvider) validatePhoneNumber(phoneNumber string) (string, error) {
	if phoneNumber == "" {
		return "", fmt.Errorf("phone number is required")
	}

	// Remove common formatting characters
	cleaned := strings.ReplaceAll(phoneNumber, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")

	// Add + prefix if missing
	if !strings.HasPrefix(cleaned, "+") {
		cleaned = "+" + cleaned
	}

	// Validate format
	if !phoneRegex.MatchString(cleaned) {
		return "", fmt.Errorf("invalid phone number format: %s", phoneNumber)
	}

	return cleaned, nil
}

// extractMessageBody extracts SMS body from message content
func (sp *SMSProvider) extractMessageBody(content map[string]interface{}) (string, error) {
	// Try different content keys
	for _, key := range []string{"body", "text", "message", "content"} {
		if bodyVal, ok := content[key]; ok {
			if body, ok := bodyVal.(string); ok {
				if body == "" {
					return "", fmt.Errorf("message body cannot be empty")
				}

				// SMS length validation (160 characters for single SMS)
				if len(body) > 1600 { // Allow up to 10 SMS segments
					return "", fmt.Errorf("message too long: %d characters (max 1600)", len(body))
				}

				return body, nil
			}
		}
	}

	return "", fmt.Errorf("message body is required")
}

// createHTTPRequest creates the HTTP request for the SMS provider
func (sp *SMSProvider) createHTTPRequest(ctx context.Context, smsReq *SMSRequest) (*http.Request, error) {
	// Create form data for Twilio-style API
	formData := fmt.Sprintf("To=%s&From=%s&Body=%s",
		smsReq.To, smsReq.From, smsReq.Body)

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", sp.config.APIEndpoint, strings.NewReader(formData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(sp.config.AccountSID, sp.config.AuthToken)

	// Add custom headers
	for key, value := range sp.config.Headers {
		req.Header.Set(key, value)
	}

	return req, nil
}

// parseResponse parses the HTTP response from the SMS provider
func (sp *SMSProvider) parseResponse(resp *http.Response) (*domain.ProviderResponse, error) {
	// Parse response based on status code
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted:
		return sp.parseSuccessResponse(resp)
	case http.StatusTooManyRequests:
		return nil, sp.handleRateLimitResponse(resp)
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, errors.NewProviderAuthError(sp.GetProviderInfo().ID)
	case http.StatusBadRequest:
		return nil, sp.handleBadRequestResponse(resp)
	default:
		return nil, sp.handleErrorResponse(resp)
	}
}

// parseSuccessResponse parses successful response
func (sp *SMSProvider) parseSuccessResponse(resp *http.Response) (*domain.ProviderResponse, error) {
	var smsResp SMSResponse
	if err := json.NewDecoder(resp.Body).Decode(&smsResp); err != nil {
		// If we can't parse the response, still consider it successful
		return &domain.ProviderResponse{
			MessageID:    fmt.Sprintf("sms_%d", time.Now().Unix()),
			Status:       domain.DeliveryStatusSent,
			ProviderID:   sp.GetProviderInfo().ID,
			DeliveredAt:  time.Now(),
			ResponseData: map[string]interface{}{"raw_response": "unparseable"},
		}, nil
	}

	return &domain.ProviderResponse{
		MessageID:   smsResp.SID,
		Status:      sp.mapProviderStatus(smsResp.Status),
		ProviderID:  sp.GetProviderInfo().ID,
		DeliveredAt: time.Now(),
		ResponseData: map[string]interface{}{
			"provider_message_id": smsResp.SID,
			"to":                  smsResp.To,
			"from":                smsResp.From,
		},
	}, nil
}

// handleRateLimitResponse handles rate limit responses
func (sp *SMSProvider) handleRateLimitResponse(resp *http.Response) error {
	retryAfter := 60 * time.Second // Default retry after

	if retryHeader := resp.Header.Get("Retry-After"); retryHeader != "" {
		if duration, err := time.ParseDuration(retryHeader + "s"); err == nil {
			retryAfter = duration
		}
	}

	return errors.NewProviderRateLimitError(sp.GetProviderInfo().ID, retryAfter)
}

// handleBadRequestResponse handles bad request responses
func (sp *SMSProvider) handleBadRequestResponse(resp *http.Response) error {
	var smsResp SMSResponse
	if err := json.NewDecoder(resp.Body).Decode(&smsResp); err != nil {
		return errors.NewProviderConfigError("invalid request format")
	}

	// Check for specific error codes
	switch smsResp.ErrorCode {
	case "21211": // Invalid phone number
		return errors.NewInvalidRecipientError(smsResp.To, "invalid phone number format")
	case "21408": // Permission denied for phone number
		return errors.NewInvalidRecipientError(smsResp.To, "permission denied for phone number")
	case "21614": // Invalid sender number
		return errors.NewProviderConfigError("invalid sender phone number")
	default:
		return errors.NewProviderConfigError(smsResp.ErrorMessage)
	}
}

// handleErrorResponse handles error responses
func (sp *SMSProvider) handleErrorResponse(resp *http.Response) error {
	var smsResp SMSResponse
	if err := json.NewDecoder(resp.Body).Decode(&smsResp); err != nil {
		return errors.NewProviderUnavailableError(sp.GetProviderInfo().ID,
			fmt.Sprintf("HTTP %d: failed to parse error response", resp.StatusCode))
	}

	return errors.NewProviderUnavailableError(sp.GetProviderInfo().ID, smsResp.ErrorMessage)
}

// mapProviderStatus maps provider-specific status to domain status
func (sp *SMSProvider) mapProviderStatus(providerStatus string) domain.DeliveryStatus {
	switch strings.ToLower(providerStatus) {
	case "delivered":
		return domain.DeliveryStatusDelivered
	case "sent", "queued", "accepted":
		return domain.DeliveryStatusSent
	case "failed", "undelivered":
		return domain.DeliveryStatusFailed
	case "receiving", "received":
		return domain.DeliveryStatusDelivered
	default:
		return domain.DeliveryStatusSent
	}
}

// GetSupportedChannels returns the channels this provider supports
func (sp *SMSProvider) GetSupportedChannels() []domain.NotificationChannel {
	return []domain.NotificationChannel{domain.ChannelSMS}
}

// ValidateMessage validates if the message can be sent via this provider
func (sp *SMSProvider) ValidateMessage(message *domain.Message) error {
	if message.Channel != domain.ChannelSMS {
		return errors.NewProviderConfigError(fmt.Sprintf("unsupported channel: %s", message.Channel))
	}

	// Validate phone number
	if _, err := sp.validatePhoneNumber(message.Recipient.Address); err != nil {
		return errors.NewInvalidRecipientError(message.Recipient.ID, err.Error())
	}

	// Validate content
	if message.Content == nil {
		return errors.NewProviderConfigError("message content is required")
	}

	if _, err := sp.extractMessageBody(message.Content); err != nil {
		return errors.NewProviderConfigError(err.Error())
	}

	return nil
}

// EstimateSegments estimates the number of SMS segments for the message
func (sp *SMSProvider) EstimateSegments(body string) int {
	// Basic SMS segment calculation
	// Single SMS: 160 characters (GSM 7-bit) or 70 characters (UCS-2)
	// Multi-part SMS: 153 characters per segment (GSM 7-bit) or 67 characters (UCS-2)

	bodyLen := len(body)
	if bodyLen == 0 {
		return 0
	}

	// Check if message contains non-GSM characters (simplified check)
	isUCS2 := false
	for _, r := range body {
		if r > 127 {
			isUCS2 = true
			break
		}
	}

	if isUCS2 {
		// UCS-2 encoding
		if bodyLen <= 70 {
			return 1
		}
		return (bodyLen + 66) / 67 // 67 chars per segment for multi-part
	} else {
		// GSM 7-bit encoding
		if bodyLen <= 160 {
			return 1
		}
		return (bodyLen + 152) / 153 // 153 chars per segment for multi-part
	}
}
