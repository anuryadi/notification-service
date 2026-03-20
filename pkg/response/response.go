package response

import (
	"net/http"

	"github.com/anuryadi/notification-service/internal/delivery/http/dto"
	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/labstack/echo/v4"
)

// Success sends a success response
func Success(c echo.Context, message string, data interface{}) error {
	return c.JSON(http.StatusOK, dto.NewSuccessResponse(message, http.StatusOK, data))
}

// Created sends a created response
func Created(c echo.Context, message string, data interface{}) error {
	return c.JSON(http.StatusCreated, dto.NewSuccessResponse(message, http.StatusCreated, data))
}

// NoContent sends a no content response
func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

// Paginated sends a paginated response
func Paginated(c echo.Context, message string, data interface{}, pagination *domain.Pagination) error {
	return c.JSON(http.StatusOK, dto.NewPaginatedResponse(message, http.StatusOK, data, pagination))
}

// BadRequest sends a bad request error
func BadRequest(c echo.Context, message string, errors interface{}) error {
	return c.JSON(http.StatusBadRequest, dto.NewErrorResponse(message, http.StatusBadRequest, errors))
}

// NotFound sends a not found error
func NotFound(c echo.Context, message string) error {
	return c.JSON(http.StatusNotFound, dto.NewErrorResponse(message, http.StatusNotFound, nil))
}

// Unauthorized sends an unauthorized error
func Unauthorized(c echo.Context, message string) error {
	return c.JSON(http.StatusUnauthorized, dto.NewErrorResponse(message, http.StatusUnauthorized, nil))
}

// Forbidden sends a forbidden error
func Forbidden(c echo.Context, message string) error {
	return c.JSON(http.StatusForbidden, dto.NewErrorResponse(message, http.StatusForbidden, nil))
}

// InternalServerError sends an internal server error
func InternalServerError(c echo.Context, message string) error {
	return c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(message, http.StatusInternalServerError, nil))
}
