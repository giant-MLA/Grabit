package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/chat-integration-service/config"
	"github.com/paymentplatform/chat-integration-service/database"
	"github.com/paymentplatform/chat-integration-service/handlers"
	"github.com/paymentplatform/chat-integration-service/models"
	"github.com/paymentplatform/chat-integration-service/services"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()
	log.Printf("Starting chat integration service on %s", cfg.ServerAddress)

	// Connect to database
	db, err := gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connection established")

	// Configure database connection pool
	dbConfig := database.DBConfig{
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
	}

	if err := database.ConfigureDB(db, dbConfig); err != nil {
		log.Fatalf("Failed to configure database: %v", err)
	}

	// Run migrations
	if err := db.AutoMigrate(
		&models.ConversationSession{},
		&models.MessageLog{},
	); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migrations completed")

	// Initialize services
	stateMachine := services.NewStateMachine()
	parser := services.NewMessageParser()
	orderClient := services.NewOrderClient(cfg.OrderServiceURL)

	conversationService := services.NewConversationService(
		db,
		stateMachine,
		parser,
		orderClient,
		cfg.DefaultPlatformID,
	)
	log.Println("Services initialized")

	// Initialize handlers
	webhookHandler := handlers.NewWebhookHandler(conversationService, cfg.WhatsAppWebhookToken)
	log.Println("Handlers initialized")

	// Setup routes
	r := gin.Default()

	// Health check
	r.GET("/health", handlers.HealthCheck)

	// WhatsApp webhook endpoints
	r.GET("/webhook/whatsapp", webhookHandler.VerifyWebhook)
	r.POST("/webhook/whatsapp", webhookHandler.HandleWebhook)

	// Mock endpoint for testing without WhatsApp
	r.POST("/api/mock/message", webhookHandler.MockMessage)

	log.Println("Routes configured")

	// Start server
	log.Printf("Server listening on %s", cfg.ServerAddress)
	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
