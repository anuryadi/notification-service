package route

import (
	"github.com/anuryadi/notification-service/internal/delivery/http/handler"
	"github.com/anuryadi/notification-service/pkg/config"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

type RouteConfig struct {
	Echo           *echo.Echo
	UserHandler    *handler.UserHandler
	HealthHandler  *handler.HealthHandler
	MetricsHandler *handler.MetricsHandler
	Config         *config.Config
}

func Setup(cfg *RouteConfig) {
	// Health check
	cfg.Echo.GET("/health", cfg.HealthHandler.HealthCheck)

	// Metrics (Prometheus)
	cfg.Echo.GET("/metrics", cfg.MetricsHandler.Metrics)

	// Swagger (only in development)
	if cfg.Config.App.Env == "development" {
		cfg.Echo.GET("/swagger/*", echoSwagger.WrapHandler)
	}

	// API v1
	v1 := cfg.Echo.Group("/api/v1")
	{
		users := v1.Group("/users")
		users.POST("", cfg.UserHandler.CreateUser)
		users.GET("", cfg.UserHandler.GetUserList)
		users.GET("/:id", cfg.UserHandler.GetUserByID)
	}
}
