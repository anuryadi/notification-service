package middleware

import (
	"bytes"
	"io"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type bodyDumpResponseWriter struct {
	io.Writer
	echo.Response
}

func (w *bodyDumpResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

// RequestLogger logs request and response bodies (use only in development)
func RequestLogger(logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			res := c.Response()

			// Read request body
			var reqBody []byte
			if req.Body != nil {
				reqBody, _ = io.ReadAll(req.Body)
				req.Body = io.NopCloser(bytes.NewBuffer(reqBody))
			}

			// Capture response body
			resBody := new(bytes.Buffer)
			mw := io.MultiWriter(res.Writer, resBody)
			writer := &bodyDumpResponseWriter{Writer: mw, Response: *res}
			res.Writer = writer

			start := time.Now()
			err := next(c)
			latency := time.Since(start)

			// Log request and response
			logger.Info("HTTP Request",
				zap.String("request_id", c.Get("request_id").(string)),
				zap.String("method", req.Method),
				zap.String("uri", req.RequestURI),
				zap.String("request_body", string(reqBody)),
				zap.Int("status", res.Status),
				zap.String("response_body", resBody.String()),
				zap.Duration("latency", latency),
			)

			return err
		}
	}
}
