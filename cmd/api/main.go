package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anuryadi/notification-service/internal/delivery/http/handler"
	custommw "github.com/anuryadi/notification-service/internal/delivery/http/middleware"
	"github.com/anuryadi/notification-service/internal/delivery/http/route"
	"github.com/anuryadi/notification-service/internal/repository"
	"github.com/anuryadi/notification-service/internal/usecase"
	"github.com/anuryadi/notification-service/pkg/config"
	"github.com/anuryadi/notification-service/pkg/database"
	"github.com/anuryadi/notification-service/pkg/logger"
	"github.com/anuryadi/notification-service/pkg/validator"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// @title Go Boilerplate API
// @version 1.0
// @description Production-ready Go boilerplate with Clean Architecture
// @host localhost:8080
// @BasePath /
func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// Initialize logger
	log, err := logger.New(cfg.Log.Level)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer log.Sync()

	// Initialize database
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.Fatal(fmt.Sprintf("Failed to connect to database: %v", err))
	}
	defer db.Close()

	// Initialize Redis
	redisClient, err := database.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Fatal(fmt.Sprintf("Failed to connect to Redis: %v", err))
	}
	defer redisClient.Close()

	// Initialize validator
	customValidator := validator.New()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize usecases
	userUsecase := usecase.NewUserUsecase(userRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userUsecase, customValidator)
	healthHandler := handler.NewHealthHandler(db, redisClient)
	metricsHandler := handler.NewMetricsHandler()

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = custommw.CustomHTTPErrorHandler

	// Middleware
	e.Use(middleware.Recover())
	e.Use(custommw.CORS(cfg.CORS.AllowedOrigins))
	e.Use(custommw.Security())
	e.Use(custommw.RequestID())
	e.Use(custommw.Logger(log))
	e.Use(custommw.Metrics())
	e.Use(custommw.Timeout(30 * time.Second))

	// Rate limiting
	rateLimiter := custommw.NewRateLimiter(cfg.Server.RateLimit, cfg.Server.RateBurst)
	e.Use(rateLimiter.Limit())

	// Setup routes
	route.Setup(&route.RouteConfig{
		Echo:           e,
		UserHandler:    userHandler,
		HealthHandler:  healthHandler,
		MetricsHandler: metricsHandler,
		Config:         cfg,
	})

	// Start server
	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		log.Info(fmt.Sprintf("Server starting on %s", addr))
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatal(fmt.Sprintf("Server failed to start: %v", err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal(fmt.Sprintf("Server forced to shutdown: %v", err))
	}

	log.Info("Server exited")
}
