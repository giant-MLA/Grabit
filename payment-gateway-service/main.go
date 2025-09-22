package main

import (
	"time"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/config"
	"github.com/paymentplatform/payment-gateway-service/database"
	"github.com/paymentplatform/payment-gateway-service/handlers"
	"github.com/paymentplatform/payment-gateway-service/metrics"
	"github.com/paymentplatform/payment-gateway-service/services"
	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/paymentplatform/payment-gateway-service/utils/logger"
	"github.com/paymentplatform/payment-gateway-service/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Initialize logger
	appLogger := logger.New()
	appLogger.Info("Starting payment gateway service")

	// Initialize metrics collector
	metricsCollector := metrics.NewMetricsCollector(appLogger)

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

	// Ping database to ensure connectivity
	if err := database.PingDB(db); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	appLogger.Info("Database connectivity verified")

	// Run migrations
	if err := db.AutoMigrate(&models.Wallet{}, &models.Transaction{}); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	appLogger.Info("Database migrations completed")

	// Initialize services
	walletService := services.NewWalletService(db)
	appLogger.Info("Wallet service initialized")

	// Initialize Kafka producer
	kafkaProducer, err := services.NewKafkaProducer(cfg.KafkaBrokers, "payment-events")
	if err != nil {
		log.Fatalf("Failed to initialize Kafka producer: %v", err)
	}
	defer kafkaProducer.Close()
	// Initialize transaction service
	transactionService := services.NewTransactionService(db, walletService, kafkaProducer)
	appLogger.Info("Transaction service initialized")

	// Initialize handlers
	walletHandler := handlers.NewWalletHandler(walletService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)
	appLogger.Info("Handlers initialized")

	// Setup routes
	r := gin.Default()
	
	// Apply general middleware
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.LoggingMiddleware(appLogger, metricsCollector))
	r.Use(middleware.RateLimiter(100, 200)) // 100 requests per second, burst of 200
	r.Use(middleware.Timeout(30 * time.Second))
	
	// Public endpoints
	r.GET("/health", handlers.HealthCheck)
	
	// Protected endpoints
	authorized := r.Group("/")
	authorized.Use(middleware.AuthMiddleware())
	{
		// Wallet endpoints
		authorized.POST("/wallets/:userId", walletHandler.CreateWallet)
		authorized.GET("/wallets/:userId", walletHandler.GetWallet)
		
		// Transaction endpoints
		authorized.POST("/wallets/:userId/reserve", transactionHandler.ReservePayment)
		authorized.POST("/transactions/:orderId/release", transactionHandler.ReleaseFunds)
		authorized.POST("/transactions/:orderId/cancel", transactionHandler.CancelTransaction)
		authorized.GET("/transactions/:orderId", transactionHandler.GetTransaction)
	}

	appLogger.Info("Routes configured")

	// Start server
	appLogger.Infof("Starting server on %s", cfg.ServerAddress)
	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}