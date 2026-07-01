package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/payment-gateway-service/config"
	"github.com/paymentplatform/payment-gateway-service/database"
	pkgbasst "github.com/paymentplatform/payment-gateway-service/internal/basst"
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

	// BASST dual-write adapter + SDK bridge used by BasstAuthMiddleware.
	basstCfg := pkgbasst.Load()
	basstMirror := pkgbasst.New(basstCfg, nil)
	if basstCfg.Enabled {
		appLogger.Infof("BASST dual-write enabled: base=%s client=%s", basstCfg.BaseURL, basstCfg.ClientID)
	} else {
		appLogger.Info("BASST dual-write disabled (BASST_ENABLED!=true) \xE2\x80\x94 using dev auth")
	}
	basstSDK := basstMirror.SDKClient() // nil when disabled
	transactionService := services.NewTransactionService(db, walletService, producer, cfg)
	deliveryCalculator := services.NewDeliveryCostCalculator()
	deliveryHandler := handlers.NewDeliveryHandler(deliveryCalculator, transactionService)

	walletHandler := handlers.NewWalletHandler(walletService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	// Long-running consumer for order-events. The handler triggers escrow
	// release when PACKAGE_QR_SCANNED arrives, matching the dash_ride
	// recipient-scan flow on top of the standard OrderEvent DELIVERED.
	services.StartOrderEventsConsumer(cfg, func(event map[string]any) {
		status, _ := event["status"].(string)
		orderID, _ := event["orderId"].(string)
		packageID, _ := event["packageId"].(string)
		if orderID == "" {
			return
		}
		// Package QR scan triggers escrow release.
		if status == "PACKAGE_QR_SCANNED" || (packageID != "" && status == "DELIVERED") {
			if err := transactionService.ReleaseDeliveryEscrow(orderID); err != nil {
				appLogger.Errorf("release delivery escrow failed for order %s: %v", orderID, err)
			} else {
				appLogger.Infof("Released delivery escrow for order %s (package %s)", orderID, packageID)
			}
			return
		}
		// Package cancellation refunds escrow.
		if status == "PACKAGE_CANCELLED" {
			if err := transactionService.CancelDeliveryEscrow(orderID); err != nil {
				appLogger.Errorf("cancel delivery escrow failed for order %s: %v", orderID, err)
			}
		}
	})

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.Timeout(30 * time.Second))

	// Public endpoints
	r.GET("/health", handlers.HealthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	authorized := r.Group("/")
	authorized.Use(middleware.BasstAuthMiddleware(basstSDK, !basstCfg.Enabled))
	{
		authorized.POST("/wallets/:userId", walletHandler.CreateWallet)
		authorized.GET("/wallets/:userId", walletHandler.GetWallet)
		authorized.POST("/wallets/:userId/reserve", transactionHandler.ReservePayment)

		// Package delivery endpoints (dash_ride "Send a Package" flow)
		authorized.POST("/delivery/quote", deliveryHandler.QuoteDelivery)
		authorized.POST("/wallets/:userId/delivery/reserve", deliveryHandler.ReserveDeliveryPayment)
		authorized.POST("/delivery/:orderId/assign-driver", deliveryHandler.AssignDeliveryDriver)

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
