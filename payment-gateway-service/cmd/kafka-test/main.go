package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"github.com/paymentplatform/payment-gateway-service/services"
	"github.com/segmentio/kafka-go"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: kafka-test <producer|consumer>")
		os.Exit(1)
	}

	command := os.Args[1]
	brokers := []string{"localhost:9093"} // Updated to use port 9093
	topic := "payment-events"

	switch command {
	case "producer":
		testProducer(brokers, topic)
	case "consumer":
		testConsumer(brokers, topic)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Usage: kafka-test <producer|consumer>")
		os.Exit(1)
	}
}

func testProducer(brokers []string, topic string) {
	fmt.Println("Testing Kafka producer connection...")

	producer, err := services.NewKafkaProducer(brokers, topic)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer producer.Close()

	// Test connection by checking if we can create a topic
	fmt.Println("Checking if topic exists or can be created...")
	
	// Send a test message
	testMessage := fmt.Sprintf(`{"test": "kafka connection test", "timestamp": "%s", "type": "producer_test"}`, time.Now().Format(time.RFC3339))
	err = producer.Publish(topic, testMessage)
	if err != nil {
		log.Printf("Failed to publish message to Kafka: %v", err)
		fmt.Println("This might be because:")
		fmt.Println("1. Kafka is not running")
		fmt.Println("2. The topic doesn't exist yet (Kafka will create it automatically)")
		fmt.Println("3. Network connectivity issues")
		fmt.Println("4. Authentication/authorization issues")
	} else {
		fmt.Println("Successfully published test message to Kafka")
	}
}

func testConsumer(brokers []string, topic string) {
	fmt.Println("Testing Kafka consumer connection...")
	fmt.Println("Press Ctrl+C to stop...")

	// First, let's try to create a connection to check if Kafka is reachable
	dialer := &kafka.Dialer{
		Timeout:   10 * time.Second,
		DualStack: true,
	}

	conn, err := dialer.DialContext(context.Background(), "tcp", brokers[0])
	if err != nil {
		log.Fatalf("Failed to connect to Kafka broker: %v", err)
	}
	conn.Close()
	fmt.Println("Successfully connected to Kafka broker")

	// Now try to consume messages
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: "payment-test-group",
		// Reduce timeouts for testing
		MaxWait:  3 * time.Second,
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	})

	defer reader.Close()

	// Try to read metadata to check if topic exists
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_, err = reader.FetchMessage(ctx)
	cancel()

	if err != nil {
		fmt.Printf("Note: %v\n", err)
		fmt.Println("This might be normal if:")
		fmt.Println("1. No messages are available in the topic")
		fmt.Println("2. The consumer group is initializing")
		fmt.Println("3. The topic doesn't exist yet (will be created when messages are sent)")
		fmt.Println("\nTrying to consume messages anyway (will timeout if none available)...")
	}

	// Read messages in a loop with proper error handling
	for i := 0; i < 5; i++ { // Try 5 times then exit
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		m, err := reader.ReadMessage(ctx)
		cancel()

		if err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				fmt.Printf("Attempt %d: No messages available (timeout)\n", i+1)
				continue
			} else {
				fmt.Printf("Attempt %d: Error reading message: %v\n", i+1, err)
				// Check if it's the group coordinator error we're seeing
				if err.Error() == "[15] Group Coordinator Not Available: the broker returns this error code for group coordinator requests, offset commits, and most group management requests if the offsets topic has not yet been created, or if the group coordinator is not active" {
					fmt.Println("This is a common error when Kafka is starting up or topics haven't been created yet.")
					fmt.Println("Try sending a message first using the producer test, then run the consumer again.")
				}
				continue
			}
		}

		fmt.Printf("Received message: %s\n", string(m.Value))
		break // Exit after first message
	}
	
	fmt.Println("Consumer test completed.")
}