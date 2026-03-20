package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/internal/provider"
	"github.com/anuryadi/notification-service/pkg/circuitbreaker"
	"github.com/anuryadi/notification-service/pkg/errors"
	"go.uber.org/zap"
)

// EmailProvider implements email delivery using SendGrid/SES
type EmailProvider struct {
	*provider.BaseProvider
	config EmailConfig
	client HTTPClient
}

// EmailConfig holds email provider configuration
type EmailConfig struct {
	APIKey      string            `json:"api_key"`
	APIEndpoint string            `json:"api_endpoint"`
	FromEmail   string            `json:"from_email"`
	FromName    string            `json:"from_name"`
	Headers     map[string]string `json:"headers,omitempty"`
	Timeout     time.Duration     `json:"timeout"`
}

// HTTPClient interface for HTTP operations (allows mocking)
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// EmailRequest represents an email send request
type EmailRequest struct {
	To          []string          `json:"to"`
	CC          []string          `json:"cc,omitempty"`
	BCC         []string          `json:"bcc,omitempty"`
	Subject     string            `json:"subject"`
	HTMLContent string            `json:"html_content,omitempty"`
	TextContent string            `json:"text_content,omitempty"`
	Attachments []EmailAttachment `json:"attachments,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// EmailAttachment represents an email attachment
type EmailAttachment struct {
	Filename    string `json:"filename"`
	Content     []byte `json:"content"`
	ContentType string `json:"content_type"`
}

// EmailResponse represents the provider's response
type EmailResponse struct {
	MessageID    string            `json:"message_id"`
	Status       string            `json:"status"`
	Recipients   []RecipientStatus `json:"recipients,omitempty"`
	ErrorMessage string            `json:"error_message,omitempty"`
}

// RecipientStatus represents individual recipient status
type RecipientStatus struct {
	Email  string `json:"email"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// NewEmailProvider creates a new email provider
func NewEmailProvider(
	providerConfig domain.ProviderConfig,
	emailConfig EmailConfig,
	cb *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
	client HTTPClient,
) (*EmailProvider, error) {
	baseProvider := provider.NewBaseProvider(providerConfig, cb, logger)

	// Validate email-specific configuration
	if emailConfig.APIKey == "" {
		return nil, errors.NewProviderConfigError("email API key is required")
	}
	if emailConfig.APIEndpoint == "" {
		return nil, errors.NewProviderConfigError("email API endpoint is required")
	}
	if emailConfig.FromEmail == "" {
		return nil, errors.NewProviderConfigError("from email is required")
	}
	if emailConfig.Timeout == 0 {
		emailConfig.Timeout = 30 * time.Second
	}

	return &EmailProvider{
		BaseProvider: baseProvider,
		config:       emailConfig,
		client:       client,
	}, nil
}

// SendMessage implements the Provider interface for email delivery
func (ep *EmailProvider) SendMessage(ctx context.Context, message *domain.Message) (*domain.ProviderResponse, error) {
	// Convert domain message to email request
	emailReq, err := ep.convertToEmailRequest(message)
	if err != nil {
		return nil, errors.NewProviderConfigError(fmt.Sprintf("failed to convert message: %v", err))
	}

	// Execute with resilience patterns
	return ep.ExecuteWithResilience(ctx, func() (*domain.ProviderResponse, error) {
		return ep.sendEmail(ctx, emailReq)
	})
}

// sendEmail performs the actual email sending
func (ep *EmailProvider) sendEmail(ctx context.Context, emailReq *EmailRequest) (*domain.ProviderResponse, error) {
	// Create HTTP request
	req, err := ep.createHTTPRequest(ctx, emailReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Execute HTTP request
	resp, err := ep.client.Do(req)
	if err != nil {
		return nil, errors.NewProviderTimeoutError(ep.GetProviderInfo().ID, ep.config.Timeout)
	}
	defer resp.Body.Close()

	// Parse response
	return ep.parseResponse(resp)
}

// convertToEmailRequest converts domain message to email request
func (ep *EmailProvider) convertToEmailRequest(message *domain.Message) (*EmailRequest, error) {
	// Parse recipient
	recipients, err := ep.parseRecipients(message.Recipient)
	if err != nil {
		return nil, fmt.Errorf("invalid recipient format: %w", err)
	}

	// Parse content
	subject, htmlContent, textContent, err := ep.parseContent(message.Content)
	if err != nil {
		return nil, fmt.Errorf("invalid content format: %w", err)
	}

	return &EmailRequest{
		To:          recipients,
		Subject:     subject,
		HTMLContent: htmlContent,
		TextContent: textContent,
		Headers:     ep.config.Headers,
	}, nil
}

// parseRecipients parses recipient information from domain format
func (ep *EmailProvider) parseRecipients(recipient domain.Recipient) ([]string, error) {
	// For email, recipient.Address should contain email address
	if recipient.Address == "" {
		return nil, fmt.Errorf("email address is required")
	}

	// Validate email format (basic validation)
	if !strings.Contains(recipient.Address, "@") {
		return nil, fmt.Errorf("invalid email format: %s", recipient.Address)
	}

	return []string{recipient.Address}, nil
}

// parseContent parses message content for email format
func (ep *EmailProvider) parseContent(content map[string]interface{}) (subject, htmlContent, textContent string, err error) {
	// Extract subject
	if subjectVal, ok := content["subject"]; ok {
		if subject, ok = subjectVal.(string); !ok {
			return "", "", "", fmt.Errorf("subject must be a string")
		}
	} else {
		return "", "", "", fmt.Errorf("subject is required for email")
	}

	// Extract HTML content
	if htmlVal, ok := content["html"]; ok {
		if htmlContent, ok = htmlVal.(string); !ok {
			return "", "", "", fmt.Errorf("html content must be a string")
		}
	}

	// Extract text content
	if textVal, ok := content["text"]; ok {
		if textContent, ok = textVal.(string); !ok {
			return "", "", "", fmt.Errorf("text content must be a string")
		}
	}

	// At least one content type is required
	if htmlContent == "" && textContent == "" {
		return "", "", "", fmt.Errorf("either html or text content is required")
	}

	return subject, htmlContent, textContent, nil
}

// createHTTPRequest creates the HTTP request for the email provider
func (ep *EmailProvider) createHTTPRequest(ctx context.Context, emailReq *EmailRequest) (*http.Request, error) {
	// Convert to provider-specific format (this would be SendGrid/SES specific)
	payload := map[string]interface{}{
		"personalizations": []map[string]interface{}{
			{
				"to": ep.formatRecipients(emailReq.To),
			},
		},
		"from": map[string]string{
			"email": ep.config.FromEmail,
			"name":  ep.config.FromName,
		},
		"subject": emailReq.Subject,
		"content": ep.formatContent(emailReq),
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", ep.config.APIEndpoint, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+ep.config.APIKey)

	// Add custom headers
	for key, value := range ep.config.Headers {
		req.Header.Set(key, value)
	}

	return req, nil
}

// formatRecipients formats recipients for the provider API
func (ep *EmailProvider) formatRecipients(emails []string) []map[string]string {
	recipients := make([]map[string]string, len(emails))
	for i, email := range emails {
		recipients[i] = map[string]string{"email": email}
	}
	return recipients
}

// formatContent formats content for the provider API
func (ep *EmailProvider) formatContent(emailReq *EmailRequest) []map[string]string {
	var content []map[string]string

	if emailReq.TextContent != "" {
		content = append(content, map[string]string{
			"type":  "text/plain",
			"value": emailReq.TextContent,
		})
	}

	if emailReq.HTMLContent != "" {
		content = append(content, map[string]string{
			"type":  "text/html",
			"value": emailReq.HTMLContent,
		})
	}

	return content
}

// parseResponse parses the HTTP response from the email provider
func (ep *EmailProvider) parseResponse(resp *http.Response) (*domain.ProviderResponse, error) {
	// Parse response based on status code
	switch resp.StatusCode {
	case http.StatusOK, http.StatusAccepted:
		return ep.parseSuccessResponse(resp)
	case http.StatusTooManyRequests:
		return nil, ep.handleRateLimitResponse(resp)
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, errors.NewProviderAuthError(ep.GetProviderInfo().ID)
	default:
		return nil, ep.handleErrorResponse(resp)
	}
}

// parseSuccessResponse parses successful response
func (ep *EmailProvider) parseSuccessResponse(resp *http.Response) (*domain.ProviderResponse, error) {
	var emailResp EmailResponse
	if err := json.NewDecoder(resp.Body).Decode(&emailResp); err != nil {
		// If we can't parse the response, still consider it successful
		return &domain.ProviderResponse{
			MessageID:    fmt.Sprintf("email_%d", time.Now().Unix()),
			Status:       domain.DeliveryStatusSent,
			ProviderID:   ep.GetProviderInfo().ID,
			DeliveredAt:  time.Now(),
			ResponseData: map[string]interface{}{"raw_response": "unparseable"},
		}, nil
	}

	return &domain.ProviderResponse{
		MessageID:   emailResp.MessageID,
		Status:      ep.mapProviderStatus(emailResp.Status),
		ProviderID:  ep.GetProviderInfo().ID,
		DeliveredAt: time.Now(),
		ResponseData: map[string]interface{}{
			"provider_message_id": emailResp.MessageID,
			"recipients":          emailResp.Recipients,
		},
	}, nil
}

// handleRateLimitResponse handles rate limit responses
func (ep *EmailProvider) handleRateLimitResponse(resp *http.Response) error {
	retryAfter := 60 * time.Second // Default retry after

	if retryHeader := resp.Header.Get("Retry-After"); retryHeader != "" {
		if duration, err := time.ParseDuration(retryHeader + "s"); err == nil {
			retryAfter = duration
		}
	}

	return errors.NewProviderRateLimitError(ep.GetProviderInfo().ID, retryAfter)
}

// handleErrorResponse handles error responses
func (ep *EmailProvider) handleErrorResponse(resp *http.Response) error {
	var emailResp EmailResponse
	if err := json.NewDecoder(resp.Body).Decode(&emailResp); err != nil {
		return errors.NewProviderUnavailableError(ep.GetProviderInfo().ID,
			fmt.Sprintf("HTTP %d: failed to parse error response", resp.StatusCode))
	}

	return errors.NewProviderUnavailableError(ep.GetProviderInfo().ID, emailResp.ErrorMessage)
}

// mapProviderStatus maps provider-specific status to domain status
func (ep *EmailProvider) mapProviderStatus(providerStatus string) domain.DeliveryStatus {
	switch strings.ToLower(providerStatus) {
	case "sent", "delivered":
		return domain.DeliveryStatusDelivered
	case "pending", "queued":
		return domain.DeliveryStatusSent
	case "failed", "bounced":
		return domain.DeliveryStatusFailed
	case "rejected":
		return domain.DeliveryStatusFailed
	default:
		return domain.DeliveryStatusSent
	}
}

// GetSupportedChannels returns the channels this provider supports
func (ep *EmailProvider) GetSupportedChannels() []domain.NotificationChannel {
	return []domain.NotificationChannel{domain.ChannelEmail}
}

// ValidateMessage validates if the message can be sent via this provider
func (ep *EmailProvider) ValidateMessage(message *domain.Message) error {
	if message.Channel != domain.ChannelEmail {
		return errors.NewProviderConfigError(fmt.Sprintf("unsupported channel: %s", message.Channel))
	}

	// Validate recipient
	if message.Recipient.Address == "" {
		return errors.NewInvalidRecipientError(message.Recipient.ID, "email address is required")
	}

	if !strings.Contains(message.Recipient.Address, "@") {
		return errors.NewInvalidRecipientError(message.Recipient.ID, "invalid email format")
	}

	// Validate content
	if message.Content == nil {
		return errors.NewProviderConfigError("message content is required")
	}

	if _, ok := message.Content["subject"]; !ok {
		return errors.NewProviderConfigError("email subject is required")
	}

	return nil
}
