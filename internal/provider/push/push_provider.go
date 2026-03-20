package push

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

// PushProvider implements push notification delivery using FCM
type PushProvider struct {
	*provider.BaseProvider
	config PushConfig
	client HTTPClient
}

// PushConfig holds push notification provider configuration
type PushConfig struct {
	ServerKey   string            `json:"server_key"`
	ProjectID   string            `json:"project_id"`
	APIEndpoint string            `json:"api_endpoint"`
	Headers     map[string]string `json:"headers,omitempty"`
	Timeout     time.Duration     `json:"timeout"`
}

// HTTPClient interface for HTTP operations (allows mocking)
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// PushRequest represents a push notification send request
type PushRequest struct {
	To           string            `json:"to,omitempty"`           // Device token
	Topic        string            `json:"topic,omitempty"`        // Topic name
	Condition    string            `json:"condition,omitempty"`    // Condition expression
	Notification *PushNotification `json:"notification,omitempty"` // Notification payload
	Data         map[string]string `json:"data,omitempty"`         // Data payload
	Android      *AndroidConfig    `json:"android,omitempty"`      // Android-specific config
	APNS         *APNSConfig       `json:"apns,omitempty"`         // iOS-specific config
	WebPush      *WebPushConfig    `json:"webpush,omitempty"`      // Web push config
}

// PushNotification represents the notification payload
type PushNotification struct {
	Title    string `json:"title,omitempty"`
	Body     string `json:"body,omitempty"`
	ImageURL string `json:"image,omitempty"`
	Sound    string `json:"sound,omitempty"`
	Badge    string `json:"badge,omitempty"`
	Tag      string `json:"tag,omitempty"`
	Color    string `json:"color,omitempty"`
	Icon     string `json:"icon,omitempty"`
}

// AndroidConfig represents Android-specific configuration
type AndroidConfig struct {
	CollapseKey           string               `json:"collapse_key,omitempty"`
	Priority              string               `json:"priority,omitempty"`
	TTL                   string               `json:"ttl,omitempty"`
	RestrictedPackageName string               `json:"restricted_package_name,omitempty"`
	Data                  map[string]string    `json:"data,omitempty"`
	Notification          *AndroidNotification `json:"notification,omitempty"`
}

// AndroidNotification represents Android-specific notification
type AndroidNotification struct {
	Title        string   `json:"title,omitempty"`
	Body         string   `json:"body,omitempty"`
	Icon         string   `json:"icon,omitempty"`
	Color        string   `json:"color,omitempty"`
	Sound        string   `json:"sound,omitempty"`
	Tag          string   `json:"tag,omitempty"`
	ClickAction  string   `json:"click_action,omitempty"`
	BodyLocKey   string   `json:"body_loc_key,omitempty"`
	BodyLocArgs  []string `json:"body_loc_args,omitempty"`
	TitleLocKey  string   `json:"title_loc_key,omitempty"`
	TitleLocArgs []string `json:"title_loc_args,omitempty"`
}

// APNSConfig represents iOS-specific configuration
type APNSConfig struct {
	Headers map[string]string `json:"headers,omitempty"`
	Payload *APNSPayload      `json:"payload,omitempty"`
}

// APNSPayload represents iOS notification payload
type APNSPayload struct {
	APS  *APSPayload            `json:"aps,omitempty"`
	Data map[string]interface{} `json:",inline"`
}

// APSPayload represents the APS dictionary
type APSPayload struct {
	Alert            interface{} `json:"alert,omitempty"`
	Badge            int         `json:"badge,omitempty"`
	Sound            string      `json:"sound,omitempty"`
	ContentAvailable int         `json:"content-available,omitempty"`
	MutableContent   int         `json:"mutable-content,omitempty"`
	Category         string      `json:"category,omitempty"`
	ThreadID         string      `json:"thread-id,omitempty"`
}

// WebPushConfig represents web push configuration
type WebPushConfig struct {
	Headers      map[string]string    `json:"headers,omitempty"`
	Data         map[string]string    `json:"data,omitempty"`
	Notification *WebPushNotification `json:"notification,omitempty"`
}

// WebPushNotification represents web push notification
type WebPushNotification struct {
	Title   string                 `json:"title,omitempty"`
	Body    string                 `json:"body,omitempty"`
	Icon    string                 `json:"icon,omitempty"`
	Badge   string                 `json:"badge,omitempty"`
	Image   string                 `json:"image,omitempty"`
	Actions []WebPushAction        `json:"actions,omitempty"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// WebPushAction represents web push action
type WebPushAction struct {
	Action string `json:"action"`
	Title  string `json:"title"`
	Icon   string `json:"icon,omitempty"`
}

// PushResponse represents the provider's response
type PushResponse struct {
	MessageID    int64        `json:"message_id,omitempty"`
	MulticastID  int64        `json:"multicast_id,omitempty"`
	Success      int          `json:"success,omitempty"`
	Failure      int          `json:"failure,omitempty"`
	Results      []PushResult `json:"results,omitempty"`
	ErrorMessage string       `json:"error,omitempty"`
}

// PushResult represents individual push result
type PushResult struct {
	MessageID      string `json:"message_id,omitempty"`
	RegistrationID string `json:"registration_id,omitempty"`
	Error          string `json:"error,omitempty"`
}

// NewPushProvider creates a new push notification provider
func NewPushProvider(
	providerConfig domain.ProviderConfig,
	pushConfig PushConfig,
	cb *circuitbreaker.CircuitBreaker,
	logger *zap.Logger,
	client HTTPClient,
) (*PushProvider, error) {
	baseProvider := provider.NewBaseProvider(providerConfig, cb, logger)

	// Validate push-specific configuration
	if pushConfig.ServerKey == "" {
		return nil, errors.NewProviderConfigError("push server key is required")
	}
	if pushConfig.APIEndpoint == "" {
		pushConfig.APIEndpoint = "https://fcm.googleapis.com/fcm/send"
	}
	if pushConfig.Timeout == 0 {
		pushConfig.Timeout = 30 * time.Second
	}

	return &PushProvider{
		BaseProvider: baseProvider,
		config:       pushConfig,
		client:       client,
	}, nil
}

// SendMessage implements the Provider interface for push notification delivery
func (pp *PushProvider) SendMessage(ctx context.Context, message *domain.Message) (*domain.ProviderResponse, error) {
	// Convert domain message to push request
	pushReq, err := pp.convertToPushRequest(message)
	if err != nil {
		return nil, errors.NewProviderConfigError(fmt.Sprintf("failed to convert message: %v", err))
	}

	// Execute with resilience patterns
	return pp.ExecuteWithResilience(ctx, func() (*domain.ProviderResponse, error) {
		return pp.sendPushNotification(ctx, pushReq)
	})
}

// sendPushNotification performs the actual push notification sending
func (pp *PushProvider) sendPushNotification(ctx context.Context, pushReq *PushRequest) (*domain.ProviderResponse, error) {
	// Create HTTP request
	req, err := pp.createHTTPRequest(ctx, pushReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Execute HTTP request
	resp, err := pp.client.Do(req)
	if err != nil {
		return nil, errors.NewProviderTimeoutError(pp.GetProviderInfo().ID, pp.config.Timeout)
	}
	defer resp.Body.Close()

	// Parse response
	return pp.parseResponse(resp)
}

// convertToPushRequest converts domain message to push request
func (pp *PushProvider) convertToPushRequest(message *domain.Message) (*PushRequest, error) {
	// Validate recipient (device token or topic)
	target, targetType, err := pp.parseTarget(message.Recipient)
	if err != nil {
		return nil, fmt.Errorf("invalid recipient: %w", err)
	}

	// Parse notification content
	notification, data, err := pp.parseContent(message.Content)
	if err != nil {
		return nil, fmt.Errorf("invalid content: %w", err)
	}

	// Create push request
	pushReq := &PushRequest{
		Notification: notification,
		Data:         data,
	}

	// Set target based on type
	switch targetType {
	case "token":
		pushReq.To = target
	case "topic":
		pushReq.Topic = target
	case "condition":
		pushReq.Condition = target
	}

	// Add platform-specific configurations if provided
	pp.addPlatformConfigs(pushReq, message.Content)

	return pushReq, nil
}

// parseTarget parses the recipient to determine target type and value
func (pp *PushProvider) parseTarget(recipient domain.Recipient) (string, string, error) {
	if recipient.Address == "" {
		return "", "", fmt.Errorf("recipient address is required")
	}

	address := recipient.Address

	// Determine target type based on address format
	if strings.HasPrefix(address, "/topics/") {
		return address, "topic", nil
	}

	if strings.Contains(address, " && ") || strings.Contains(address, " || ") {
		return address, "condition", nil
	}

	// Assume it's a device token
	if len(address) < 10 {
		return "", "", fmt.Errorf("invalid device token format")
	}

	return address, "token", nil
}

// parseContent parses message content for push notification format
func (pp *PushProvider) parseContent(content map[string]interface{}) (*PushNotification, map[string]string, error) {
	notification := &PushNotification{}
	data := make(map[string]string)

	// Extract title
	if titleVal, ok := content["title"]; ok {
		if title, ok := titleVal.(string); ok {
			notification.Title = title
		}
	}

	// Extract body
	if bodyVal, ok := content["body"]; ok {
		if body, ok := bodyVal.(string); ok {
			notification.Body = body
		}
	}

	// Extract optional fields
	if imageVal, ok := content["image"]; ok {
		if image, ok := imageVal.(string); ok {
			notification.ImageURL = image
		}
	}

	if soundVal, ok := content["sound"]; ok {
		if sound, ok := soundVal.(string); ok {
			notification.Sound = sound
		}
	}

	if iconVal, ok := content["icon"]; ok {
		if icon, ok := iconVal.(string); ok {
			notification.Icon = icon
		}
	}

	// Extract data payload
	if dataVal, ok := content["data"]; ok {
		if dataMap, ok := dataVal.(map[string]interface{}); ok {
			for key, value := range dataMap {
				if strValue, ok := value.(string); ok {
					data[key] = strValue
				} else {
					data[key] = fmt.Sprintf("%v", value)
				}
			}
		}
	}

	// Validate that we have at least title or body
	if notification.Title == "" && notification.Body == "" && len(data) == 0 {
		return nil, nil, fmt.Errorf("notification must have title, body, or data")
	}

	return notification, data, nil
}

// addPlatformConfigs adds platform-specific configurations
func (pp *PushProvider) addPlatformConfigs(pushReq *PushRequest, content map[string]interface{}) {
	// Android configuration
	if androidVal, ok := content["android"]; ok {
		if androidMap, ok := androidVal.(map[string]interface{}); ok {
			pushReq.Android = pp.parseAndroidConfig(androidMap)
		}
	}

	// iOS configuration
	if apnsVal, ok := content["apns"]; ok {
		if apnsMap, ok := apnsVal.(map[string]interface{}); ok {
			pushReq.APNS = pp.parseAPNSConfig(apnsMap)
		}
	}

	// Web push configuration
	if webpushVal, ok := content["webpush"]; ok {
		if webpushMap, ok := webpushVal.(map[string]interface{}); ok {
			pushReq.WebPush = pp.parseWebPushConfig(webpushMap)
		}
	}
}

// parseAndroidConfig parses Android-specific configuration
func (pp *PushProvider) parseAndroidConfig(androidMap map[string]interface{}) *AndroidConfig {
	config := &AndroidConfig{}

	if priority, ok := androidMap["priority"].(string); ok {
		config.Priority = priority
	}
	if ttl, ok := androidMap["ttl"].(string); ok {
		config.TTL = ttl
	}
	if collapseKey, ok := androidMap["collapse_key"].(string); ok {
		config.CollapseKey = collapseKey
	}

	return config
}

// parseAPNSConfig parses iOS-specific configuration
func (pp *PushProvider) parseAPNSConfig(apnsMap map[string]interface{}) *APNSConfig {
	config := &APNSConfig{}

	if payload, ok := apnsMap["payload"].(map[string]interface{}); ok {
		config.Payload = &APNSPayload{}
		if aps, ok := payload["aps"].(map[string]interface{}); ok {
			config.Payload.APS = &APSPayload{}
			if badge, ok := aps["badge"].(float64); ok {
				config.Payload.APS.Badge = int(badge)
			}
			if sound, ok := aps["sound"].(string); ok {
				config.Payload.APS.Sound = sound
			}
		}
	}

	return config
}

// parseWebPushConfig parses web push configuration
func (pp *PushProvider) parseWebPushConfig(webpushMap map[string]interface{}) *WebPushConfig {
	config := &WebPushConfig{}

	if notification, ok := webpushMap["notification"].(map[string]interface{}); ok {
		config.Notification = &WebPushNotification{}
		if title, ok := notification["title"].(string); ok {
			config.Notification.Title = title
		}
		if body, ok := notification["body"].(string); ok {
			config.Notification.Body = body
		}
	}

	return config
}

// createHTTPRequest creates the HTTP request for FCM
func (pp *PushProvider) createHTTPRequest(ctx context.Context, pushReq *PushRequest) (*http.Request, error) {
	// Marshal to JSON
	jsonData, err := json.Marshal(pushReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", pp.config.APIEndpoint, strings.NewReader(string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "key="+pp.config.ServerKey)

	// Add custom headers
	for key, value := range pp.config.Headers {
		req.Header.Set(key, value)
	}

	return req, nil
}

// parseResponse parses the HTTP response from FCM
func (pp *PushProvider) parseResponse(resp *http.Response) (*domain.ProviderResponse, error) {
	// Parse response based on status code
	switch resp.StatusCode {
	case http.StatusOK:
		return pp.parseSuccessResponse(resp)
	case http.StatusBadRequest:
		return nil, pp.handleBadRequestResponse(resp)
	case http.StatusUnauthorized:
		return nil, errors.NewProviderAuthError(pp.GetProviderInfo().ID)
	case http.StatusTooManyRequests:
		return nil, pp.handleRateLimitResponse(resp)
	default:
		return nil, pp.handleErrorResponse(resp)
	}
}

// parseSuccessResponse parses successful response
func (pp *PushProvider) parseSuccessResponse(resp *http.Response) (*domain.ProviderResponse, error) {
	var pushResp PushResponse
	if err := json.NewDecoder(resp.Body).Decode(&pushResp); err != nil {
		// If we can't parse the response, still consider it successful
		return &domain.ProviderResponse{
			MessageID:    fmt.Sprintf("push_%d", time.Now().Unix()),
			Status:       domain.DeliveryStatusSent,
			ProviderID:   pp.GetProviderInfo().ID,
			DeliveredAt:  time.Now(),
			ResponseData: map[string]interface{}{"raw_response": "unparseable"},
		}, nil
	}

	// Determine overall status
	status := domain.DeliveryStatusSent
	if pushResp.Success > 0 && pushResp.Failure == 0 {
		status = domain.DeliveryStatusDelivered
	} else if pushResp.Failure > 0 && pushResp.Success == 0 {
		status = domain.DeliveryStatusFailed
	}

	messageID := fmt.Sprintf("%d", pushResp.MessageID)
	if messageID == "0" {
		messageID = fmt.Sprintf("push_%d", time.Now().Unix())
	}

	return &domain.ProviderResponse{
		MessageID:   messageID,
		Status:      status,
		ProviderID:  pp.GetProviderInfo().ID,
		DeliveredAt: time.Now(),
		ResponseData: map[string]interface{}{
			"multicast_id": pushResp.MulticastID,
			"success":      pushResp.Success,
			"failure":      pushResp.Failure,
			"results":      pushResp.Results,
		},
	}, nil
}

// handleBadRequestResponse handles bad request responses
func (pp *PushProvider) handleBadRequestResponse(resp *http.Response) error {
	var pushResp PushResponse
	if err := json.NewDecoder(resp.Body).Decode(&pushResp); err != nil {
		return errors.NewProviderConfigError("invalid request format")
	}

	return errors.NewProviderConfigError(pushResp.ErrorMessage)
}

// handleRateLimitResponse handles rate limit responses
func (pp *PushProvider) handleRateLimitResponse(resp *http.Response) error {
	retryAfter := 60 * time.Second // Default retry after

	if retryHeader := resp.Header.Get("Retry-After"); retryHeader != "" {
		if duration, err := time.ParseDuration(retryHeader + "s"); err == nil {
			retryAfter = duration
		}
	}

	return errors.NewProviderRateLimitError(pp.GetProviderInfo().ID, retryAfter)
}

// handleErrorResponse handles error responses
func (pp *PushProvider) handleErrorResponse(resp *http.Response) error {
	var pushResp PushResponse
	if err := json.NewDecoder(resp.Body).Decode(&pushResp); err != nil {
		return errors.NewProviderUnavailableError(pp.GetProviderInfo().ID,
			fmt.Sprintf("HTTP %d: failed to parse error response", resp.StatusCode))
	}

	return errors.NewProviderUnavailableError(pp.GetProviderInfo().ID, pushResp.ErrorMessage)
}

// GetSupportedChannels returns the channels this provider supports
func (pp *PushProvider) GetSupportedChannels() []domain.NotificationChannel {
	return []domain.NotificationChannel{domain.ChannelPush}
}

// ValidateMessage validates if the message can be sent via this provider
func (pp *PushProvider) ValidateMessage(message *domain.Message) error {
	if message.Channel != domain.ChannelPush {
		return errors.NewProviderConfigError(fmt.Sprintf("unsupported channel: %s", message.Channel))
	}

	// Validate target
	if _, _, err := pp.parseTarget(message.Recipient); err != nil {
		return errors.NewInvalidRecipientError(message.Recipient.ID, err.Error())
	}

	// Validate content
	if message.Content == nil {
		return errors.NewProviderConfigError("message content is required")
	}

	if _, _, err := pp.parseContent(message.Content); err != nil {
		return errors.NewProviderConfigError(err.Error())
	}

	return nil
}
