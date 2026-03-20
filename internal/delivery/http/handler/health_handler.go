package handler

import (
	"net/http"

	"github.com/anuryadi/notification-service/internal/delivery/http/dto"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	db    *sqlx.DB
	redis *redis.Client
}

func NewHealthHandler(db *sqlx.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redis,
	}
}

// HealthCheck godoc
// @Summary Health check endpoint
// @Tags health
// @Produce json
// @Success 200 {object} dto.Response
// @Failure 503 {object} dto.ErrorResponse
// @Router /health [get]
func (h *HealthHandler) HealthCheck(c echo.Context) error {
	ctx := c.Request().Context()

	status := map[string]string{
		"postgres": "ok",
		"redis":    "ok",
	}

	if err := h.db.PingContext(ctx); err != nil {
		status["postgres"] = "error: " + err.Error()
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		status["redis"] = "error: " + err.Error()
	}

	code := http.StatusOK
	if status["postgres"] != "ok" || status["redis"] != "ok" {
		code = http.StatusServiceUnavailable
	}

	return c.JSON(code, dto.NewSuccessResponse("Health check", code, status))
}
