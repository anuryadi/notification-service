package middleware

import (
	"net/http"

	"github.com/anuryadi/notification-service/internal/delivery/http/dto"
	apperrors "github.com/anuryadi/notification-service/pkg/errors"
	"github.com/labstack/echo/v4"
)

func ErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	code := apperrors.GetStatusCode(err)
	message := apperrors.GetMessage(err)
	details := apperrors.GetDetails(err)

	// Log error for 5xx errors
	if code >= 500 {
		c.Logger().Error(err)
	}

	response := dto.NewErrorResponse(message, code, details)

	if err := c.JSON(code, response); err != nil {
		c.Logger().Error(err)
	}
}

func CustomHTTPErrorHandler(err error, c echo.Context) {
	// Handle Echo's HTTPError
	if he, ok := err.(*echo.HTTPError); ok {
		code := he.Code
		message := http.StatusText(code)

		if msg, ok := he.Message.(string); ok {
			message = msg
		}

		response := dto.NewErrorResponse(message, code, nil)
		if err := c.JSON(code, response); err != nil {
			c.Logger().Error(err)
		}
		return
	}

	// Handle custom AppError
	ErrorHandler(err, c)
}
