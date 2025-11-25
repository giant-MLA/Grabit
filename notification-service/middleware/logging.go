package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/notification-service/utils"
)

func LoggingMiddleware(logger *utils.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		duration := time.Since(startTime)
		statusCode := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		logger.Infof("%s %s %d %v", method, path, statusCode, duration)
	}
}
