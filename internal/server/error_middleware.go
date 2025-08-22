package server

import (
	"errors"
	"go-otp/internal/apperr"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			var appErr *apperr.AppError
			if errors.As(err, &appErr) {
				slog.Error("error faced with", "message", appErr.Message, "error", appErr, "inside_error", appErr.Err)
				c.AbortWithStatusJSON(appErr.Code, gin.H{"error": appErr.HttpMessage})
			} else {
				slog.Error("unexpected error faced", "error", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": http.StatusText(http.StatusInternalServerError),
				})
			}
		}
	}
}
