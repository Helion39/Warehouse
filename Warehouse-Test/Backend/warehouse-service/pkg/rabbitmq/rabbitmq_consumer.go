package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"warehouse-project-go/warehouse-service/repository"

	"github.com/gofiber/fiber/v2/log"
	"github.com/streadway/amqp"
)

type RabbitMQConsumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	repo    repository.WarehouseRepositoryInterface
}

type StockReductionEvent struct {
	WarehouseID uint      `json:"warehouse_id"`
	ProductID   uint      `json:"product_id"`
	Stock       int       `json:"stock"`
	MerchantID  uint      `json:"merchant_id"`
	Timestamp   time.Time `json:"timestamp"`
}

const (
	ExchangeName = "warehouse_events"
	QueueName    = "stock_reduction_queue"
	RoutingKey   = "stock.reduction"
)

func NewRabbitMQConsumer(rabbitMQURL string, repo repository.WarehouseRepositoryInterface) (*RabbitMQConsumer, error) {
	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Declare exchange
	err = ch.ExchangeDeclare(
		ExchangeName, // name
		"topic",      // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue
	q, err := ch.QueueDeclare(
		QueueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange
	err = ch.QueueBind(
		q.Name,       // queue name
		RoutingKey,   // routing key
		ExchangeName, // exchange
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to bind queue: %w", err)
	}

	return &RabbitMQConsumer{
		conn:    conn,
		channel: ch,
		repo:    repo,
	}, nil
}

// StartConsuming mulai mengkonsumsi message dari RabbitMQ
func (rc *RabbitMQConsumer) StartConsuming(ctx context.Context) error {
	msgs, err := rc.channel.Consume(
		QueueName, // queue
		"",        // consumer
		false,     // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	log.Infof("[RabbitMQConsumer] Started consuming messages from queue: %s", QueueName)

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Infof("[RabbitMQConsumer] Stopping consumer due to context cancellation")
				return
			case msg := <-msgs:
				rc.handleMessage(ctx, msg)
			}
		}
	}()

	return nil
}

// handleMessage menangani message yang diterima dari RabbitMQ
func (rc *RabbitMQConsumer) handleMessage(ctx context.Context, msg amqp.Delivery) {
	log.Infof("[RabbitMQConsumer] Received message: %s", string(msg.Body))

	var event StockReductionEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Errorf("[RabbitMQConsumer] Failed to unmarshal message: %v", err)
		msg.Nack(false, false) // Reject message
		return
	}

	// Process stock reduction
	if err := rc.processStockReduction(ctx, event); err != nil {
		log.Errorf("[RabbitMQConsumer] Failed to process stock reduction: %v", err)
		msg.Nack(false, true) // Reject and requeue
		return
	}

	// Acknowledge message
	msg.Ack(false)
	log.Infof("[RabbitMQConsumer] Successfully processed stock reduction event: warehouse=%d, product=%d, stock=%d",
		event.WarehouseID, event.ProductID, event.Stock)
}

// processStockReduction memproses pengurangan stock warehouse
func (rc *RabbitMQConsumer) processStockReduction(ctx context.Context, event StockReductionEvent) error {
	// Cari warehouse product berdasarkan warehouse_id dan product_id
	warehouseProduct, err := rc.repo.GetWarehouseProductByWarehouseAndProduct(ctx, event.WarehouseID, event.ProductID)
	if err != nil {
		return fmt.Errorf("failed to get warehouse product: %w", err)
	}

	// Hitung stock baru
	newStock := warehouseProduct.Stock - event.Stock
	if newStock < 0 {
		return fmt.Errorf("insufficient stock: available %d, requested %d", warehouseProduct.Stock, event.Stock)
	}

	// Update stock
	warehouseProduct.Stock = newStock
	if err := rc.repo.UpdateWarehouseProduct(ctx, warehouseProduct); err != nil {
		return fmt.Errorf("failed to update warehouse product stock: %w", err)
	}

	log.Infof("[RabbitMQConsumer] Successfully reduced stock: warehouse=%d, product=%d, old_stock=%d, new_stock=%d, reduction=%d",
		event.WarehouseID, event.ProductID, warehouseProduct.Stock+event.Stock, newStock, event.Stock)

	return nil
}

// Close menutup koneksi RabbitMQ
func (rc *RabbitMQConsumer) Close() error {
	if rc.channel != nil {
		if err := rc.channel.Close(); err != nil {
			return fmt.Errorf("failed to close channel: %w", err)
		}
	}
	if rc.conn != nil {
		if err := rc.conn.Close(); err != nil {
			return fmt.Errorf("failed to close connection: %w", err)
		}
	}
	return nil
}
