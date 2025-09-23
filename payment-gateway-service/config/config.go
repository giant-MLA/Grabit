package config

import (
	"os"
	"strings"
)

type Config struct {
	DBSource      string
	ServerAddress string
	KafkaBrokers  []string
}

func LoadConfig() *Config {
	return &Config{
		DBSource:      getEnv("DB_SOURCE", "host=localhost port=5432 user=postgres password=postgres dbname=payment_gateway sslmode=disable"),
		ServerAddress: getEnv("SERVER_ADDRESS", ":8080"),
		KafkaBrokers:  getEnvAsSlice("KAFKA_BROKERS", []string{"localhost:9093"}), // Updated to use port 9093
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvAsSlice(key string, fallback []string) []string {
	if value, exists := os.LookupEnv(key); exists {
		return splitCommaSeparated(value)
	}
	return fallback
}

func splitCommaSeparated(s string) []string {
	if s == "" {
		return []string{}
	}
	result := []string{}
	for _, item := range strings.Split(s, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}