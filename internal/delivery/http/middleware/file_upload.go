package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

type FileUploadConfig struct {
	MaxSize      int64    // in bytes
	AllowedTypes []string // MIME types
	AllowedExts  []string // file extensions
}

func FileUpload(config FileUploadConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get file from request
			file, err := c.FormFile("file")
			if err != nil {
				return next(c)
			}

			// Check file size
			if file.Size > config.MaxSize {
				return echo.NewHTTPError(http.StatusBadRequest, "File size exceeds maximum allowed")
			}

			// Check file extension
			if len(config.AllowedExts) > 0 {
				ext := strings.ToLower(file.Filename[strings.LastIndex(file.Filename, ".")+1:])
				allowed := false
				for _, allowedExt := range config.AllowedExts {
					if ext == allowedExt {
						allowed = true
						break
					}
				}
				if !allowed {
					return echo.NewHTTPError(http.StatusBadRequest, "File type not allowed")
				}
			}

			// Check MIME type
			if len(config.AllowedTypes) > 0 {
				src, err := file.Open()
				if err != nil {
					return err
				}
				defer src.Close()

				buffer := make([]byte, 512)
				_, err = src.Read(buffer)
				if err != nil {
					return err
				}

				mimeType := http.DetectContentType(buffer)
				allowed := false
				for _, allowedType := range config.AllowedTypes {
					if strings.HasPrefix(mimeType, allowedType) {
						allowed = true
						break
					}
				}
				if !allowed {
					return echo.NewHTTPError(http.StatusBadRequest, "File MIME type not allowed")
				}
			}

			return next(c)
		}
	}
}
