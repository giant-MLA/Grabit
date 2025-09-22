package middleware

import (
	"time"
	
	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/metrics"
	"github.com/paymentplatform/payment-gateway-service/utils/logger"
)

// LoggingMiddleware returns a middleware that logs HTTP requests
func LoggingMiddleware(l *logger.Logger, metricsCollector *metrics.MetricsCollector) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		
		// Process request
		c.Next()
		
		// Calculate latency
		latency := time.Since(start)
		
		// Log the request
		l.InfoWithMetadata(
			"HTTP request processed",
			logger.LogMetadata{
				Method:     c.Request.Method,
				URL:        c.Request.URL.Path,
				StatusCode: c.Writer.Status(),
				Latency:    latency.String(),
			},
		)
		
		// Record metrics
		metricsCollector.RecordHTTPRequest(
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency,
		)
	}
}