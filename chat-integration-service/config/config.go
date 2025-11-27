package config

import "os"

type Config struct {
	ServerAddress string
	DBSource      string

	// WhatsApp Configuration
	WhatsAppAPIKey       string
	WhatsAppPhoneID      string
	WhatsAppWebhookToken string

	// Service URLs
	OrderServiceURL   string
	PaymentServiceURL string

	// Default Platform ID
	DefaultPlatformID string

	// Session Configuration
	SessionTimeoutMinutes int
}

func LoadConfig() *Config {
	return &Config{
		ServerAddress: getEnv("SERVER_ADDRESS", ":8085"),
		DBSource:      getEnv("DB_SOURCE", "host=postgres port=5432 user=postgres password=admin dbname=chat_service_db sslmode=disable"),

		WhatsAppAPIKey:       getEnv("WHATSAPP_API_KEY", ""),
		WhatsAppPhoneID:      getEnv("WHATSAPP_PHONE_ID", ""),
		WhatsAppWebhookToken: getEnv("WHATSAPP_WEBHOOK_TOKEN", "your_webhook_token"),

		OrderServiceURL:   getEnv("ORDER_SERVICE_URL", "http://order-management:8085"),
		PaymentServiceURL: getEnv("PAYMENT_SERVICE_URL", "http://payment-gateway:8080"),

		DefaultPlatformID:     getEnv("DEFAULT_PLATFORM_ID", "platform-001"),
		SessionTimeoutMinutes: 30,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
