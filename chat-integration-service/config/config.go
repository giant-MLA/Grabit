package config

import "os"

type Config struct {
	ServerAddress      string
	DBSource           string
	WhatsAppAPIKey     string
	WhatsAppPhoneID    string
	WhatsAppWebhookToken string
	WhatsAppAppSecret  string
	OrderServiceURL    string
	DefaultPlatformID  string
	JWTSecret          string
}

func LoadConfig() *Config {
	return &Config{
		ServerAddress:        getEnv("SERVER_ADDRESS", ":8085"),
		DBSource:             getEnv("DB_SOURCE", "host=postgres port=5432 user=postgres password=admin dbname=chat_service_db sslmode=disable"),
		WhatsAppAPIKey:       getEnv("WHATSAPP_API_KEY", ""),
		WhatsAppPhoneID:      getEnv("WHATSAPP_PHONE_ID", ""),
		WhatsAppWebhookToken: getEnv("WHATSAPP_WEBHOOK_TOKEN", "change-me-whatsapp-verify-token"),
		WhatsAppAppSecret:    getEnv("WHATSAPP_APP_SECRET", ""),
		OrderServiceURL:      getEnv("ORDER_SERVICE_URL", "http://order-management:8083"),
		DefaultPlatformID:    getEnv("DEFAULT_PLATFORM_ID", "platform-001"),
		JWTSecret:            getEnv("JWT_SECRET", "change-me-jwt-32byte-secret"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
