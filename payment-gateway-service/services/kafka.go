package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/paymentplatform/payment-gateway-service/config"
	"github.com/paymentplatform/payment-gateway-service/constants"
	"github.com/segmentio/kafka-go"
)

// StartOrderEventsConsumer subscribes to `order-events` from order-management
// and records activity (audit) — currently a no-op placeholder, but wires the
// long-running consumer into main.go so we don't dead-code it.
func StartOrderEventsConsumer(cfg *config.Config, onEvent func(map[string]any)) {
	if len(cfg.KafkaBrokers) == 0 {
		return
	}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.KafkaBrokers,
		Topic:          constants.KafkaTopicOrderEvents,
		GroupID:        "payment-gateway",
		MinBytes:       1,
		MaxBytes:       10 << 20,
		StartOffset:    kafka.LastOffset,
		CommitInterval: time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		log.Println("order-events consumer shutting down")
		cancel()
		_ = reader.Close()
	}()

	go func() {
		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("order-events read err: %v", err)
				continue
			}
			var event map[string]any
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("order-events parse err: %v", err)
				continue
			}
			fmt.Printf("order-event received: %v\n", event)
			if onEvent != nil {
				onEvent(event)
			}
		}
	}()
}
