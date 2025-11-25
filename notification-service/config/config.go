package config

import (
	"os"
	"strings"
)

type Config struct {
	ServerAddress string
	DBSource      string
	KafkaBrokers  []string

	// WhatsApp configuration
	WhatsAppAPIKey  string
	WhatsAppPhoneID string

	// Twilio SMS configuration
	TwilioAccountSID  string
	TwilioAuthToken   string
	TwilioPhoneNumber string

	// SendGrid Email configuration
	SendGridAPIKey    string
	SendGridFromEmail string

	// JWT configuration
	JWTSecret string
}

func LoadConfig() *Config {
	return &Config{
		ServerAddress: getEnv("SERVER_ADDRESS", ":8083"),
		DBSource:      getEnv("DB_SOURCE", "host=postgres port=5432 user=postgres password=admin dbname=notification_service_db sslmode=disable"),
		KafkaBrokers:  strings.Split(getEnv("KAFKA_BROKERS", "kafka:29092"), ","),

		WhatsAppAPIKey:  getEnv("WHATSAPP_API_KEY", ""),
		WhatsAppPhoneID: getEnv("WHATSAPP_PHONE_ID", ""),

		TwilioAccountSID:  getEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioAuthToken:   getEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioPhoneNumber: getEnv("TWILIO_PHONE_NUMBER", ""),

		SendGridAPIKey:    getEnv("SENDGRID_API_KEY", ""),
		SendGridFromEmail: getEnv("SENDGRID_FROM_EMAIL", "noreply@paymentplatform.com"),

		JWTSecret: getEnv("JWT_SECRET", "your-secret-key"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
