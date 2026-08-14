// Package middleware contains gin middlewares for the application.
package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"jeda-backend/pkg/response"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			slog.Error("Request failed", "path", c.Request.URL.Path, "error", err)
			response.Error(c, err)
		}
	}
}
