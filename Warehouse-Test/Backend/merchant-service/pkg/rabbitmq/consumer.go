package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
	"warehouse-project-go/merchant-service/repository"

	"github.com/streadway/amqp"
)

type StockReducedEvent struct {
	MerchantID uint                  `json:"merchant_id"`
	Products   []StockReducedProduct `json:"products"`
	OrderID    string                `json:"order_id"`
	Timestamp  time.Time             `json:"timestamp"`
}

type StockReducedProduct struct {
	ProductID uint  `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

type StockConsumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	// Add your repository/service dependencies here
	merchantProductRepository repository.MerchantProductRepositoryInterface
}

// NewStockConsumer creates a new stock consumer
func NewStockConsumer(url string, merchantProductRepository repository.MerchantProductRepositoryInterface) (*StockConsumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare exchange
	err = ch.ExchangeDeclare(
		"business_events", // name - untuk semua business events
		"topic",           // type
		true,              // durable
		false,             // auto-deleted
		false,             // internal
		false,             // no-wait
		nil,               // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue for merchant stock events
	q, err := ch.QueueDeclare(
		"merchant_stock_events", // name - lebih spesifik untuk merchant
		true,                    // durable
		false,                   // delete when unused
		false,                   // exclusive
		false,                   // no-wait
		nil,                     // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange
	err = ch.QueueBind(
		q.Name,             // queue name
		"merchant.stock.*", // routing key - lebih spesifik untuk merchant
		"business_events",  // exchange
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to bind queue: %w", err)
	}

	return &StockConsumer{
		conn:                      conn,
		channel:                   ch,
		merchantProductRepository: merchantProductRepository,
	}, nil
}

// StartConsuming starts consuming stock events
func (sc *StockConsumer) StartConsuming(ctx context.Context) error {
	msgs, err := sc.channel.Consume(
		"merchant_stock_events", // queue
		"",                      // consumer
		false,                   // auto-ack
		false,                   // exclusive
		false,                   // no-local
		false,                   // no-wait
		nil,                     // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Println("Started consuming stock events...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping stock consumer...")
			return nil
		case msg := <-msgs:
			go sc.handleStockReducedEvent(msg)
		}
	}
}

// handleStockReducedEvent handles stock reduced events
func (sc *StockConsumer) handleStockReducedEvent(msg amqp.Delivery) {
	defer msg.Ack(false)

	var event StockReducedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("Failed to unmarshal stock reduced event: %v", err)
		return
	}

	log.Printf("Received stock reduced event for order %s", event.OrderID)

	// Process each product
	for _, product := range event.Products {
		if err := sc.reduceProductStock(event.MerchantID, product.ProductID, product.Quantity); err != nil {
			log.Printf("Failed to reduce stock for product %d: %v", product.ProductID, err)
			// You might want to implement retry logic or dead letter queue here
			continue
		}
		log.Printf("Successfully reduced stock for product %d by %d", product.ProductID, product.Quantity)
	}
}

// reduceProductStock reduces the stock of a product
func (sc *StockConsumer) reduceProductStock(merchantID uint, productID uint, quantity int64) error {
	// Call repository to reduce stock
	err := sc.merchantProductRepository.ReduceStock(context.Background(), merchantID, productID, quantity)
	if err != nil {
		log.Printf("Failed to reduce stock for merchant %d, product %d: %v", merchantID, productID, err)
		return err
	}

	log.Printf("Successfully reduced stock for merchant %d, product %d by %d", merchantID, productID, quantity)
	return nil
}

// Close closes the consumer connection
func (sc *StockConsumer) Close() error {
	if sc.channel != nil {
		if err := sc.channel.Close(); err != nil {
			return fmt.Errorf("failed to close channel: %w", err)
		}
	}
	if sc.conn != nil {
		if err := sc.conn.Close(); err != nil {
			return fmt.Errorf("failed to close connection: %w", err)
		}
	}
	return nil
}
