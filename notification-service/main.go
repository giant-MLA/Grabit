package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/notification-service/config"
	"github.com/paymentplatform/notification-service/database"
	"github.com/paymentplatform/notification-service/handlers"
	"github.com/paymentplatform/notification-service/middleware"
	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/services"
	"github.com/paymentplatform/notification-service/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Initialize logger
	appLogger := utils.NewLogger()
	appLogger.Info("Starting notification service")

	// Load configuration
	cfg := config.LoadConfig()
	appLogger.Infof("Configuration loaded: ServerAddress=%s", cfg.ServerAddress)

	// Connect to database
	db, err := gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	appLogger.Info("Database connection established")

	// Configure database connection pool
	dbConfig := database.DBConfig{
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
	}

	if err := database.ConfigureDB(db, dbConfig); err != nil {
		log.Fatalf("Failed to configure database: %v", err)
	}
	appLogger.Info("Database connection pool configured")

	// Run migrations
	if err := db.AutoMigrate(
		&models.Notification{},
		&models.NotificationTemplate{},
		&models.DeliveryStatus{},
	); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	appLogger.Info("Database migrations completed")

	// Initialize services
	templateService := services.NewTemplateService(db)
	whatsappService := services.NewWhatsAppService(cfg.WhatsAppAPIKey, cfg.WhatsAppPhoneID)
	smsService := services.NewSMSService(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioPhoneNumber)
	emailService := services.NewEmailService(cfg.SendGridAPIKey, cfg.SendGridFromEmail)

	notificationService := services.NewNotificationService(
		db,
		templateService,
		whatsappService,
		smsService,
		emailService,
		appLogger,
	)
	appLogger.Info("Services initialized")

	// Initialize Kafka consumer
	kafkaConsumer, err := services.NewKafkaConsumer(
		cfg.KafkaBrokers,
		"notification-events",
		"notification-service-group",
		notificationService,
		appLogger,
	)
	if err != nil {
		log.Fatalf("Failed to initialize Kafka consumer: %v", err)
	}

	// Start Kafka consumer in background
	go kafkaConsumer.Start()
	defer kafkaConsumer.Close()
	appLogger.Info("Kafka consumer started")

	// Initialize handlers
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	appLogger.Info("Handlers initialized")

	// Setup routes
	r := gin.Default()

	// Apply middleware
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggingMiddleware(appLogger))
	r.Use(middleware.Timeout(30 * time.Second))

	// Public endpoints
	r.GET("/health", handlers.HealthCheck)

	// Protected endpoints
	authorized := r.Group("/")
	authorized.Use(middleware.AuthMiddleware())
	{
		// Notification endpoints
		authorized.POST("/notifications", notificationHandler.SendNotification)
		authorized.GET("/notifications/:id", notificationHandler.GetNotification)
		authorized.GET("/notifications/:id/status", notificationHandler.GetDeliveryStatus)

		// Template endpoints
		authorized.POST("/templates", notificationHandler.CreateTemplate)
		authorized.GET("/templates/:id", notificationHandler.GetTemplate)
		authorized.PUT("/templates/:id", notificationHandler.UpdateTemplate)
	}

	appLogger.Info("Routes configured")

	// Start server
	appLogger.Infof("Starting server on %s", cfg.ServerAddress)
	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
