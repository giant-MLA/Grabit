package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/paymentplatform/notification-service/config"
	"github.com/paymentplatform/notification-service/database"
	"github.com/paymentplatform/notification-service/handlers"
	mw "github.com/paymentplatform/notification-service/middleware"
	"github.com/paymentplatform/notification-service/models"
	"github.com/paymentplatform/notification-service/services"
	"github.com/paymentplatform/notification-service/utils"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger := utils.NewLogger()
	cfg := config.LoadConfig()
	logger.Infof("starting notification-service on %s brokers=%v", cfg.ServerAddress, cfg.KafkaBrokers)

	db, err := gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	if err := database.ConfigureDB(db, database.DBConfig{
		MaxIdleConns: 5, MaxOpenConns: 50, ConnMaxLifetime: time.Hour,
	}); err != nil {
		log.Fatalf("db pool: %v", err)
	}
	if err := database.PingDB(db); err != nil {
		log.Fatalf("db ping: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Notification{},
		&models.NotificationTemplate{},
		&models.DeliveryStatus{},
	); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	templateSvc := services.NewTemplateService(db)
	whatsappSvc := services.NewWhatsAppService(cfg.WhatsAppAPIKey, cfg.WhatsAppPhoneID)
	smsSvc := services.NewSMSService(cfg.TwilioAccountSID, cfg.TwilioAuthToken, cfg.TwilioPhoneNumber)
	emailSvc := services.NewEmailService(cfg.SendGridAPIKey, cfg.SendGridFromEmail)

	notifSvc := services.NewNotificationService(db, templateSvc, whatsappSvc, smsSvc, emailSvc, logger)

	// Kafka consumers
	consumer, err := services.NewKafkaConsumer(
		cfg.KafkaBrokers,
		"notification-events",
		"notification-service",
		notifSvc,
		logger,
	)
	if err != nil {
		logger.Warnf("could not start notification-events consumer: %v", err)
	} else {
		go consumer.Start()
		defer consumer.Close()
	}

	// Bridge: order-events → notification-service SendNotification
	if err := services.OrderEventNotifier(cfg.KafkaBrokers, "order-events", "notification-order-events", notifSvc, logger); err != nil {
		logger.Warnf("order-events bridge failed: %v", err)
	}

	// Retry loop for stuck notifications.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go services.RunRetryLoop(ctx, db, notifSvc, logger, 30*time.Second)

	// Seed default package-delivery templates so the dash_ride flow has
	// something to render against on first boot.
	if err := services.SeedDeliveryTemplates(db, templateSvc); err != nil {
		logger.Warnf("delivery template seed failed: %v", err)
	}

	r := gin.Default()
	r.Use(mw.CORSMiddleware())
	r.Use(mw.Timeout(30 * time.Second))

	notificationHandler := handlers.NewNotificationHandler(notifSvc)
	deliveryNotificationHandler := handlers.NewDeliveryNotificationHandler(notifSvc)
	devTokenHandler := handlers.NewDevTokenHandler(cfg.JWTSecret)

	r.GET("/health", handlers.HealthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.POST("/auth/dev-token", devTokenHandler.Mint)

	authorized := r.Group("/")
	authorized.Use(mw.AuthMiddleware(cfg.JWTSecret))
	{
		authorized.POST("/notifications", notificationHandler.SendNotification)
		authorized.GET("/notifications/:id", notificationHandler.GetNotification)
		authorized.GET("/notifications/:id/status", notificationHandler.GetDeliveryStatus)
		authorized.POST("/templates", notificationHandler.CreateTemplate)
		authorized.GET("/templates/:id", notificationHandler.GetTemplate)
		authorized.PUT("/templates/:id", notificationHandler.UpdateTemplate)

		// Package delivery notifications (called by order-management-service
		// or by the internal Kafka consumer).
		authorized.POST("/delivery/notifications", deliveryNotificationHandler.Send)
	}

	logger.Infof("listening on %s", cfg.ServerAddress)
	srv := &http.Server{Addr: cfg.ServerAddress, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}
