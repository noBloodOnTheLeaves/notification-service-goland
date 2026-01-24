package main

// Import standard libraries
import (
	"context"       // for graceful shutdown context
	"encoding/json" // for decoding JSON messages
	"log"           // for logging
	_ "os"          // for OS signals
	"os/signal"     // capture SIGINT/SIGTERM
	"syscall"       // signal constants
	_ "time"        // for optional sleep

	"github.com/rabbitmq/amqp091-go" // RabbitMQ client library
)

// OrderCreatedMessage Define a struct matching the JSON message from Symfony
type OrderCreatedMessage struct {
	OrderID   string `json:"orderId"`
	UserID    string `json:"userId"`
	Total     string `json:"total"`
	CreatedAt string `json:"createdAt"`
}

func main() {
	// RabbitMQ connection string
	amqpURL := "amqp://app:secret@rabbitmq:5672/"

	// Connect to RabbitMQ
	conn, err := amqp091.Dial(amqpURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close() // ensure connection is closed on exit

	// Open a channel
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close() // ensure channel is closed on exit

	// Make sure the queue exists
	_, err = ch.QueueDeclare(
		"order.created", // queue name
		true,            // durable
		false,           // auto-delete
		false,           // exclusive
		false,           // no-wait
		nil,             // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Start consuming messages
	msgs, err := ch.Consume(
		"order.created", // queue name
		"",              // consumer tag (empty = auto)
		true,            // auto-acknowledge
		false,           // exclusive
		false,           // no-local (ignored by RabbitMQ)
		false,           // no-wait
		nil,             // arguments
	)
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	// Context to handle graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Println("Notification service started, waiting for messages...")

	// Loop forever until context cancelled
	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down...")
			return
		case msg := <-msgs:
			var order OrderCreatedMessage

			// Parse JSON message
			if err := json.Unmarshal(msg.Body, &order); err != nil {
				log.Printf("Failed to parse message: %v", err)
				continue
			}

			// Print order details
			log.Printf("Received order: ID=%s, UserID=%s, Total=%s, CreatedAt=%s",
				order.OrderID, order.UserID, order.Total, order.CreatedAt)
		}
	}
}
