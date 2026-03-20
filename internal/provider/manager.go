package provider

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/pkg/errors"
	"go.uber.org/zap"
)

// ProviderManager manages multiple notification providers with failover logic
type ProviderManager struct {
	providers        map[string]domain.Provider
	channelProviders map[domain.NotificationChannel][]string // channel -> provider IDs
	logger           *zap.Logger
	mu               sync.RWMutex
}

// ProviderManagerConfig holds configuration for the provider manager
type ProviderManagerConfig struct {
	Providers        map[string]domain.ProviderConfig `json:"providers"`
	ChannelProviders map[string][]string              `json:"channel_providers"` // channel -> provider IDs
	FailoverTimeout  time.Duration                    `json:"failover_timeout"`
}

// NewProviderManager creates a new provider manager
func NewProviderManager(logger *zap.Logger) *ProviderManager {
	return &ProviderManager{
		providers:        make(map[string]domain.Provider),
		channelProviders: make(map[domain.NotificationChannel][]string),
		logger:           logger,
	}
}

// RegisterProvider registers a provider with the manager
func (pm *ProviderManager) RegisterProvider(provider domain.Provider) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	info := provider.GetProviderInfo()

	// Validate provider
	if err := provider.ValidateConfiguration(context.Background()); err != nil {
		return fmt.Errorf("provider validation failed: %w", err)
	}

	// Register provider
	pm.providers[info.ID] = provider

	// Register for supported channels
	for _, channel := range provider.GetSupportedChannels() {
		if pm.channelProviders[channel] == nil {
			pm.channelProviders[channel] = make([]string, 0)
		}
		pm.channelProviders[channel] = append(pm.channelProviders[channel], info.ID)
	}

	pm.logger.Info("Provider registered",
		zap.String("provider_id", info.ID),
		zap.String("provider_name", info.Name),
		zap.String("provider_type", string(info.Type)),
		zap.Any("supported_channels", provider.GetSupportedChannels()),
	)

	return nil
}

// UnregisterProvider removes a provider from the manager
func (pm *ProviderManager) UnregisterProvider(providerID string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	provider, exists := pm.providers[providerID]
	if !exists {
		return fmt.Errorf("provider %s not found", providerID)
	}

	// Remove from providers map
	delete(pm.providers, providerID)

	// Remove from channel mappings
	for channel, providerIDs := range pm.channelProviders {
		for i, id := range providerIDs {
			if id == providerID {
				pm.channelProviders[channel] = append(providerIDs[:i], providerIDs[i+1:]...)
				break
			}
		}
		// Clean up empty channel mappings
		if len(pm.channelProviders[channel]) == 0 {
			delete(pm.channelProviders, channel)
		}
	}

	pm.logger.Info("Provider unregistered",
		zap.String("provider_id", providerID),
		zap.Any("supported_channels", provider.GetSupportedChannels()),
	)

	return nil
}

// SendMessage sends a message using the appropriate provider with failover
func (pm *ProviderManager) SendMessage(ctx context.Context, message *domain.Message) (*domain.ProviderResponse, error) {
	pm.mu.RLock()
	providerIDs, exists := pm.channelProviders[message.Channel]
	pm.mu.RUnlock()

	if !exists || len(providerIDs) == 0 {
		return nil, errors.NewProviderUnavailableError("",
			fmt.Sprintf("no providers available for channel %s", message.Channel))
	}

	// Try providers in order (primary -> secondary -> tertiary)
	var lastErr error
	for i, providerID := range providerIDs {
		pm.mu.RLock()
		provider, exists := pm.providers[providerID]
		pm.mu.RUnlock()

		if !exists {
			pm.logger.Warn("Provider not found, skipping",
				zap.String("provider_id", providerID),
				zap.String("channel", string(message.Channel)),
			)
			continue
		}

		// Check provider health before attempting
		healthStatus := provider.GetHealthStatus(ctx)
		if healthStatus == domain.HealthStatusUnhealthy {
			pm.logger.Warn("Provider unhealthy, skipping",
				zap.String("provider_id", providerID),
				zap.String("health_status", string(healthStatus)),
			)
			continue
		}

		// Validate message for this provider
		if err := provider.ValidateMessage(message); err != nil {
			pm.logger.Warn("Message validation failed for provider",
				zap.String("provider_id", providerID),
				zap.Error(err),
			)
			lastErr = err
			continue
		}

		// Attempt to send message
		pm.logger.Debug("Attempting to send message",
			zap.String("provider_id", providerID),
			zap.String("message_id", message.ID),
			zap.String("channel", string(message.Channel)),
			zap.Int("attempt", i+1),
			zap.Int("total_providers", len(providerIDs)),
		)

		response, err := provider.SendMessage(ctx, message)
		if err != nil {
			pm.logger.Warn("Provider send failed",
				zap.String("provider_id", providerID),
				zap.String("message_id", message.ID),
				zap.Error(err),
				zap.Int("attempt", i+1),
			)

			lastErr = err

			// Check if error is retryable and if we should try next provider
			if notifErr := errors.GetNotificationError(err); notifErr != nil {
				// Don't try other providers for validation errors
				if notifErr.ErrorType == domain.ErrorTypeValidation {
					return nil, err
				}
				// Don't try other providers for auth errors
				if notifErr.ErrorType == domain.ErrorTypeAuth {
					return nil, err
				}
			}

			continue
		}

		// Success
		pm.logger.Info("Message sent successfully",
			zap.String("provider_id", providerID),
			zap.String("message_id", message.ID),
			zap.String("provider_message_id", response.MessageID),
			zap.String("status", string(response.Status)),
			zap.Int("attempt", i+1),
		)

		return response, nil
	}

	// All providers failed
	if lastErr != nil {
		return nil, lastErr
	}

	return nil, errors.NewProviderUnavailableError("",
		fmt.Sprintf("all providers failed for channel %s", message.Channel))
}

// GetProvider returns a specific provider by ID
func (pm *ProviderManager) GetProvider(providerID string) (domain.Provider, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	provider, exists := pm.providers[providerID]
	if !exists {
		return nil, fmt.Errorf("provider %s not found", providerID)
	}

	return provider, nil
}

// GetProvidersForChannel returns all providers for a specific channel
func (pm *ProviderManager) GetProvidersForChannel(channel domain.NotificationChannel) []domain.Provider {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	providerIDs, exists := pm.channelProviders[channel]
	if !exists {
		return nil
	}

	providers := make([]domain.Provider, 0, len(providerIDs))
	for _, providerID := range providerIDs {
		if provider, exists := pm.providers[providerID]; exists {
			providers = append(providers, provider)
		}
	}

	return providers
}

// GetAllProviders returns all registered providers
func (pm *ProviderManager) GetAllProviders() map[string]domain.Provider {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make(map[string]domain.Provider, len(pm.providers))
	for id, provider := range pm.providers {
		result[id] = provider
	}

	return result
}

// GetHealthStatus returns the health status of all providers
func (pm *ProviderManager) GetHealthStatus(ctx context.Context) map[string]domain.HealthStatus {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	status := make(map[string]domain.HealthStatus, len(pm.providers))
	for id, provider := range pm.providers {
		status[id] = provider.GetHealthStatus(ctx)
	}

	return status
}

// GetChannelStatus returns the status of each channel (healthy/degraded/unhealthy)
func (pm *ProviderManager) GetChannelStatus(ctx context.Context) map[domain.NotificationChannel]domain.HealthStatus {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	channelStatus := make(map[domain.NotificationChannel]domain.HealthStatus)

	for channel, providerIDs := range pm.channelProviders {
		healthyCount := 0
		degradedCount := 0
		totalCount := len(providerIDs)

		for _, providerID := range providerIDs {
			if provider, exists := pm.providers[providerID]; exists {
				status := provider.GetHealthStatus(ctx)
				switch status {
				case domain.HealthStatusHealthy:
					healthyCount++
				case domain.HealthStatusDegraded:
					degradedCount++
				}
			}
		}

		// Determine channel status based on provider health
		if healthyCount > 0 {
			if healthyCount == totalCount {
				channelStatus[channel] = domain.HealthStatusHealthy
			} else {
				channelStatus[channel] = domain.HealthStatusDegraded
			}
		} else if degradedCount > 0 {
			channelStatus[channel] = domain.HealthStatusDegraded
		} else {
			channelStatus[channel] = domain.HealthStatusUnhealthy
		}
	}

	return channelStatus
}

// SetProviderPriority sets the priority order for providers in a channel
func (pm *ProviderManager) SetProviderPriority(channel domain.NotificationChannel, providerIDs []string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Validate that all provider IDs exist and support the channel
	for _, providerID := range providerIDs {
		provider, exists := pm.providers[providerID]
		if !exists {
			return fmt.Errorf("provider %s not found", providerID)
		}

		// Check if provider supports the channel
		supported := false
		for _, supportedChannel := range provider.GetSupportedChannels() {
			if supportedChannel == channel {
				supported = true
				break
			}
		}
		if !supported {
			return fmt.Errorf("provider %s does not support channel %s", providerID, channel)
		}
	}

	// Update the priority order
	pm.channelProviders[channel] = providerIDs

	pm.logger.Info("Provider priority updated",
		zap.String("channel", string(channel)),
		zap.Strings("provider_order", providerIDs),
	)

	return nil
}

// GetProviderMetrics returns metrics for all providers
func (pm *ProviderManager) GetProviderMetrics(ctx context.Context) map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	metrics := make(map[string]interface{})

	// Provider count by type
	providerTypes := make(map[string]int)
	for _, provider := range pm.providers {
		info := provider.GetProviderInfo()
		providerTypes[string(info.Type)]++
	}
	metrics["provider_count_by_type"] = providerTypes

	// Channel coverage
	channelCoverage := make(map[string]int)
	for channel, providerIDs := range pm.channelProviders {
		channelCoverage[string(channel)] = len(providerIDs)
	}
	metrics["channel_coverage"] = channelCoverage

	// Health status distribution
	healthStatus := pm.GetHealthStatus(ctx)
	healthDistribution := make(map[string]int)
	for _, status := range healthStatus {
		healthDistribution[string(status)]++
	}
	metrics["health_distribution"] = healthDistribution

	return metrics
}
