package config

import (
	"os"
	"strings"
)

// Config aggregates every environment-driven setting.
type Config struct {
	DBSource        string
	ServerAddress   string
	KafkaBrokers    []string
	QRCodeServiceURL string
	HMACSecret      string
	JWTSecret       string
	OrderServiceURL string
}

// LoadConfig builds a Config, falling back to local-dev defaults.
func LoadConfig() *Config {
	return &Config{
		DBSource:        getEnv("DB_SOURCE", "host=postgres port=5432 user=postgres password=admin dbname=payment_service_db sslmode=disable"),
		ServerAddress:   getEnv("SERVER_ADDRESS", ":8080"),
		KafkaBrokers:    getEnvAsSlice("KAFKA_BROKERS", []string{"kafka:29092"}),
		QRCodeServiceURL: getEnv("QR_CODE_SERVICE_URL", "http://qr-code-service:8000"),
		HMACSecret:      getEnv("HMAC_SECRET", "change-me-shared-with-qr-service"),
		JWTSecret:       getEnv("JWT_SECRET", "change-me-jwt-32byte-secret"),
		OrderServiceURL: getEnv("ORDER_SERVICE_URL", "http://order-management:8083"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func getEnvAsSlice(key string, fallback []string) []string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		parts := strings.Split(value, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return fallback
}
