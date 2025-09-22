package metrics

import (
	"time"
	"github.com/paymentplatform/payment-gateway-service/utils/logger"
)

// MetricsCollector collects and reports application metrics
type MetricsCollector struct {
	logger *logger.Logger
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(logger *logger.Logger) *MetricsCollector {
	return &MetricsCollector{
		logger: logger,
	}
}

// RecordTransaction records a transaction metric
func (m *MetricsCollector) RecordTransaction(status string, latency time.Duration, amount float64) {
	metadata := logger.LogMetadata{
		Service: "payment-gateway",
		Method:  "transaction",
		Latency: latency.String(),
	}
	
	m.logger.InfoWithMetadata(
		"Transaction processed",
		metadata,
	)
}

// RecordError records an error metric
func (m *MetricsCollector) RecordError(operation, errorMessage string) {
	m.logger.ErrorWithMetadata(
		"Operation failed",
		logger.LogMetadata{
			Service: "payment-gateway",
			Method:  operation,
			Error:   errorMessage,
		},
	)
}

// RecordHTTPRequest records an HTTP request metric
func (m *MetricsCollector) RecordHTTPRequest(method, url string, statusCode int, latency time.Duration) {
	m.logger.InfoWithMetadata(
		"HTTP request processed",
		logger.LogMetadata{
			Service:    "payment-gateway",
			Method:     method,
			URL:        url,
			StatusCode: statusCode,
			Latency:    latency.String(),
		},
	)
}