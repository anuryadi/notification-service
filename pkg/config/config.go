package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App          AppConfig
	Database     DatabaseConfig
	Redis        RedisConfig
	Log          LogConfig
	Server       ServerConfig
	JWT          JWTConfig
	CORS         CORSConfig
	Notification NotificationConfig
}

type AppConfig struct {
	Env  string
	Port string
}

type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type LogConfig struct {
	Level string
}

type ServerConfig struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	RateLimit    int
	RateBurst    int
}

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

type CORSConfig struct {
	AllowedOrigins string
}

type NotificationConfig struct {
	Queue          QueueConfig
	Cache          CacheConfig
	RateLimit      RateLimitConfig
	CircuitBreaker CircuitBreakerConfig
	Providers      ProvidersConfig
	Retry          RetryConfig
}

type QueueConfig struct {
	MaxWorkers        int
	BatchSize         int
	ProcessingTimeout time.Duration
	MaxRetries        int
	DeadLetterTTL     time.Duration
}

type CacheConfig struct {
	TemplateTTL  time.Duration
	RecipientTTL time.Duration
	ProviderTTL  time.Duration
	DeliveryTTL  time.Duration
	MaxMemoryMB  int
}

type RateLimitConfig struct {
	UserRequestsPerHour    int
	ProviderRequestsPerSec int
	APIRequestsPerHour     int
	WindowSize             time.Duration
	BurstMultiplier        float64
}

type CircuitBreakerConfig struct {
	FailureThreshold int
	RecoveryTimeout  time.Duration
	MonitoringPeriod time.Duration
	MinRequests      int
}

type ProvidersConfig struct {
	Email    ProviderConfig
	SMS      ProviderConfig
	Push     ProviderConfig
	WhatsApp ProviderConfig
}

type ProviderConfig struct {
	Primary    string
	Secondary  string
	Timeout    time.Duration
	MaxRetries int
}

type RetryConfig struct {
	MaxAttempts       int
	InitialDelay      time.Duration
	MaxDelay          time.Duration
	BackoffMultiplier float64
	Jitter            bool
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	config := &Config{
		App: AppConfig{
			Env:  viper.GetString("APP_ENV"),
			Port: viper.GetString("APP_PORT"),
		},
		Database: DatabaseConfig{
			Host:            viper.GetString("DB_HOST"),
			Port:            viper.GetString("DB_PORT"),
			User:            viper.GetString("DB_USER"),
			Password:        viper.GetString("DB_PASSWORD"),
			Name:            viper.GetString("DB_NAME"),
			MaxOpenConns:    getIntOrDefault("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getIntOrDefault("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getDurationOrDefault("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetString("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		Log: LogConfig{
			Level: getStringOrDefault("LOG_LEVEL", "info"),
		},
		Server: ServerConfig{
			ReadTimeout:  getDurationOrDefault("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getDurationOrDefault("SERVER_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:  getDurationOrDefault("SERVER_IDLE_TIMEOUT", 120*time.Second),
			RateLimit:    getIntOrDefault("RATE_LIMIT_RPS", 100),
			RateBurst:    getIntOrDefault("RATE_LIMIT_BURST", 200),
		},
		JWT: JWTConfig{
			Secret:     getStringOrDefault("JWT_SECRET", "change-this-secret-key"),
			Expiration: getDurationOrDefault("JWT_EXPIRATION", 24*time.Hour),
		},
		CORS: CORSConfig{
			AllowedOrigins: getStringOrDefault("CORS_ALLOWED_ORIGINS", "*"),
		},
		Notification: NotificationConfig{
			Queue: QueueConfig{
				MaxWorkers:        getIntOrDefault("NOTIFICATION_QUEUE_MAX_WORKERS", 10),
				BatchSize:         getIntOrDefault("NOTIFICATION_QUEUE_BATCH_SIZE", 100),
				ProcessingTimeout: getDurationOrDefault("NOTIFICATION_QUEUE_PROCESSING_TIMEOUT", 30*time.Second),
				MaxRetries:        getIntOrDefault("NOTIFICATION_QUEUE_MAX_RETRIES", 3),
				DeadLetterTTL:     getDurationOrDefault("NOTIFICATION_QUEUE_DLQ_TTL", 7*24*time.Hour),
			},
			Cache: CacheConfig{
				TemplateTTL:  getDurationOrDefault("NOTIFICATION_CACHE_TEMPLATE_TTL", 1*time.Hour),
				RecipientTTL: getDurationOrDefault("NOTIFICATION_CACHE_RECIPIENT_TTL", 30*time.Minute),
				ProviderTTL:  getDurationOrDefault("NOTIFICATION_CACHE_PROVIDER_TTL", 5*time.Minute),
				DeliveryTTL:  getDurationOrDefault("NOTIFICATION_CACHE_DELIVERY_TTL", 24*time.Hour),
				MaxMemoryMB:  getIntOrDefault("NOTIFICATION_CACHE_MAX_MEMORY_MB", 512),
			},
			RateLimit: RateLimitConfig{
				UserRequestsPerHour:    getIntOrDefault("NOTIFICATION_RATE_LIMIT_USER_PER_HOUR", 100),
				ProviderRequestsPerSec: getIntOrDefault("NOTIFICATION_RATE_LIMIT_PROVIDER_PER_SEC", 10),
				APIRequestsPerHour:     getIntOrDefault("NOTIFICATION_RATE_LIMIT_API_PER_HOUR", 1000),
				WindowSize:             getDurationOrDefault("NOTIFICATION_RATE_LIMIT_WINDOW", 1*time.Hour),
				BurstMultiplier:        getFloatOrDefault("NOTIFICATION_RATE_LIMIT_BURST_MULTIPLIER", 2.0),
			},
			CircuitBreaker: CircuitBreakerConfig{
				FailureThreshold: getIntOrDefault("NOTIFICATION_CB_FAILURE_THRESHOLD", 5),
				RecoveryTimeout:  getDurationOrDefault("NOTIFICATION_CB_RECOVERY_TIMEOUT", 30*time.Second),
				MonitoringPeriod: getDurationOrDefault("NOTIFICATION_CB_MONITORING_PERIOD", 1*time.Minute),
				MinRequests:      getIntOrDefault("NOTIFICATION_CB_MIN_REQUESTS", 10),
			},
			Providers: ProvidersConfig{
				Email: ProviderConfig{
					Primary:    getStringOrDefault("NOTIFICATION_EMAIL_PRIMARY_PROVIDER", "sendgrid"),
					Secondary:  getStringOrDefault("NOTIFICATION_EMAIL_SECONDARY_PROVIDER", "ses"),
					Timeout:    getDurationOrDefault("NOTIFICATION_EMAIL_TIMEOUT", 30*time.Second),
					MaxRetries: getIntOrDefault("NOTIFICATION_EMAIL_MAX_RETRIES", 3),
				},
				SMS: ProviderConfig{
					Primary:    getStringOrDefault("NOTIFICATION_SMS_PRIMARY_PROVIDER", "twilio"),
					Secondary:  getStringOrDefault("NOTIFICATION_SMS_SECONDARY_PROVIDER", ""),
					Timeout:    getDurationOrDefault("NOTIFICATION_SMS_TIMEOUT", 30*time.Second),
					MaxRetries: getIntOrDefault("NOTIFICATION_SMS_MAX_RETRIES", 3),
				},
				Push: ProviderConfig{
					Primary:    getStringOrDefault("NOTIFICATION_PUSH_PRIMARY_PROVIDER", "fcm"),
					Secondary:  getStringOrDefault("NOTIFICATION_PUSH_SECONDARY_PROVIDER", ""),
					Timeout:    getDurationOrDefault("NOTIFICATION_PUSH_TIMEOUT", 30*time.Second),
					MaxRetries: getIntOrDefault("NOTIFICATION_PUSH_MAX_RETRIES", 3),
				},
				WhatsApp: ProviderConfig{
					Primary:    getStringOrDefault("NOTIFICATION_WHATSAPP_PRIMARY_PROVIDER", "twilio"),
					Secondary:  getStringOrDefault("NOTIFICATION_WHATSAPP_SECONDARY_PROVIDER", ""),
					Timeout:    getDurationOrDefault("NOTIFICATION_WHATSAPP_TIMEOUT", 30*time.Second),
					MaxRetries: getIntOrDefault("NOTIFICATION_WHATSAPP_MAX_RETRIES", 3),
				},
			},
			Retry: RetryConfig{
				MaxAttempts:       getIntOrDefault("NOTIFICATION_RETRY_MAX_ATTEMPTS", 3),
				InitialDelay:      getDurationOrDefault("NOTIFICATION_RETRY_INITIAL_DELAY", 1*time.Second),
				MaxDelay:          getDurationOrDefault("NOTIFICATION_RETRY_MAX_DELAY", 16*time.Second),
				BackoffMultiplier: getFloatOrDefault("NOTIFICATION_RETRY_BACKOFF_MULTIPLIER", 2.0),
				Jitter:            getBoolOrDefault("NOTIFICATION_RETRY_JITTER", true),
			},
		},
	}

	return config, nil
}

func getStringOrDefault(key, defaultValue string) string {
	if viper.IsSet(key) {
		return viper.GetString(key)
	}
	return defaultValue
}

func getIntOrDefault(key string, defaultValue int) int {
	if viper.IsSet(key) {
		return viper.GetInt(key)
	}
	return defaultValue
}

func getDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	if viper.IsSet(key) {
		return viper.GetDuration(key)
	}
	return defaultValue
}

func getFloatOrDefault(key string, defaultValue float64) float64 {
	if viper.IsSet(key) {
		return viper.GetFloat64(key)
	}
	return defaultValue
}

func getBoolOrDefault(key string, defaultValue bool) bool {
	if viper.IsSet(key) {
		return viper.GetBool(key)
	}
	return defaultValue
}
