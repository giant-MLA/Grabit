package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/paymentplatform/chat-integration-service/config"
	"github.com/paymentplatform/chat-integration-service/database"
	"github.com/paymentplatform/chat-integration-service/handlers"
	"github.com/paymentplatform/chat-integration-service/middleware"
	"github.com/paymentplatform/chat-integration-service/models"
	"github.com/paymentplatform/chat-integration-service/services"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()
	log.Printf("starting chat-integration-service on %s", cfg.ServerAddress)

	db, err := gorm.Open(postgres.Open(cfg.DBSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	if err := database.ConfigureDB(db, database.DBConfig{
		MaxIdleConns:    5,
		MaxOpenConns:    50,
		ConnMaxLifetime: time.Hour,
	}); err != nil {
		log.Fatalf("db pool: %v", err)
	}
	if err := db.AutoMigrate(
		&models.ConversationSession{},
		&models.ConversationCartItem{},
		&models.MessageLog{},
	); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	sm := services.NewStateMachine()
	parser := services.NewMessageParser()
	oc := services.NewOrderClient(cfg.OrderServiceURL)
	cs := services.NewConversationService(db, sm, parser, oc, cfg.DefaultPlatformID)

	webhookHandler := handlers.NewWebhookHandler(cs, cfg.WhatsAppWebhookToken, cfg.WhatsAppAppSecret)
	wsHub := handlers.NewWSHub()
	wsHandler := handlers.NewWSHandler(wsHub)
	devTokenHandler := handlers.NewDevTokenHandler(cfg.JWTSecret)

	r := gin.Default()
	r.GET("/health", handlers.HealthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Webhook (unauthenticated, but with optional signature).
	r.GET("/webhook/whatsapp", webhookHandler.VerifyWebhook)
	r.POST("/webhook/whatsapp", webhookHandler.HandleWebhook)

	// Dev token endpoint.
	r.POST("/auth/dev-token", devTokenHandler.Mint)

	// Authenticated REST + WebSocket routes.
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		auth.POST("/api/mock/message", webhookHandler.MockMessage)
		auth.GET("/ws/:userId", wsHandler.Handle)
	}

	srv := &http.Server{Addr: cfg.ServerAddress, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
	_ = jwt.RegisteredClaims{} // keep jwt import in case middleware uses more APIs later
}
