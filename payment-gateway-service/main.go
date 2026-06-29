package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/config"
	"github.com/paymentplatform/payment-gateway-service/database"
	"github.com/paymentplatform/payment-gateway-service/handlers"
	"github.com/paymentplatform/payment-gateway-service/middleware"
	"github.com/paymentplatform/payment-gateway-service/models"
	"github.com/paymentplatform/payment-gateway-service/services"
	"github.com/paymentplatform/payment-gateway-service/utils/logger"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	appLogger := logger.New()

	cfg := config.LoadConfig()
	appLogger.Infof("Loaded config: server=%s brokers=%v qr-url=%s", cfg.ServerAddress, cfg.KafkaBrokers, cfg.QRCodeServiceURL)

	db, err := gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	if err := database.ConfigureDB(db, database.DBConfig{
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: time.Hour,
	}); err != nil {
		log.Fatalf("db pool: %v", err)
	}
	if err := database.PingDB(db); err != nil {
		log.Fatalf("db ping: %v", err)
	}
	if err := db.AutoMigrate(&models.Wallet{}, &models.Transaction{}); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	walletService := services.NewWalletService(db)
	producer, err := services.NewKafkaProducer(cfg.KafkaBrokers, "payment-events")
	if err != nil {
		log.Fatalf("kafka producer: %v", err)
	}
	defer producer.Close()
	transactionService := services.NewTransactionService(db, walletService, producer, cfg)

	walletHandler := handlers.NewWalletHandler(walletService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	// Long-running consumer for order-events (best-effort; failures only logged).
	services.StartOrderEventsConsumer(cfg, nil)

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.Timeout(30 * time.Second))

	// Public endpoints
	r.GET("/health", handlers.HealthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	authorized := r.Group("/")
	authorized.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		authorized.POST("/wallets/:userId", walletHandler.CreateWallet)
		authorized.GET("/wallets/:userId", walletHandler.GetWallet)
		authorized.POST("/wallets/:userId/reserve", transactionHandler.ReservePayment)
		authorized.POST("/transactions/:orderId/release", transactionHandler.ReleaseFunds)
		authorized.POST("/transactions/:orderId/cancel", transactionHandler.CancelTransaction)
		authorized.GET("/transactions/:orderId", transactionHandler.GetTransaction)
	}

	appLogger.Infof("Listening on %s", cfg.ServerAddress)
	srv := &http.Server{
		Addr:              cfg.ServerAddress,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
	_ = context.Background
}
