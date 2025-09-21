package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/streadway/amqp"
)

// RabbitMQServiceInterface interface untuk RabbitMQ service
type RabbitMQServiceInterface interface {
	PublishEmail(ctx context.Context, payload EmailPayload) error
	PublishNotification(ctx context.Context, payload NotificationPayload) error
	Close() error
}

// EmailPayload payload untuk email notification
type EmailPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Type     string `json:"type"`
	UserID   uint   `json:"user_id"`
	Name     string `json:"name"`
}

// NotificationPayload payload untuk general notification
type NotificationPayload struct {
	UserID  uint                   `json:"user_id"`
	Type    string                 `json:"type"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// rabbitMQService implementasi RabbitMQ service
type rabbitMQService struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  RabbitMQConfig
}

// RabbitMQConfig konfigurasi RabbitMQ
type RabbitMQConfig struct {
	Host     string
	Port     string
	User     string
	Password string
}

// NewRabbitMQService membuat instance baru dari RabbitMQ service
func NewRabbitMQService(config RabbitMQConfig) (RabbitMQServiceInterface, error) {
	// Buat connection string
	connString := fmt.Sprintf("amqp://%s:%s@%s:%s/",
		config.User,
		config.Password,
		config.Host,
		config.Port,
	)

	// Connect ke RabbitMQ
	conn, err := amqp.Dial(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}

	// Buat channel
	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %v", err)
	}

	// Tidak perlu declare exchanges karena menggunakan queue langsung

	return &rabbitMQService{
		conn:    conn,
		channel: channel,
		config:  config,
	}, nil
}

// PublishEmail publish email notification ke RabbitMQ
func (r *rabbitMQService) PublishEmail(ctx context.Context, payload EmailPayload) error {
	// Convert payload ke JSON
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal email payload: %v", err)
	}

	// Declare queue if not exists
	queue, err := r.channel.QueueDeclare(
		"email_queue", // name
		true,          // durable
		false,         // delete when unused
		false,         // exclusive
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare email queue: %v", err)
	}

	// Publish ke email queue langsung (tanpa exchange)
	err = r.channel.Publish(
		"",         // exchange (empty for default)
		queue.Name, // routing key (queue name)
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish email message: %v", err)
	}

	log.Printf("Email message published for user %d: %s", payload.UserID, payload.Type)
	return nil
}

// PublishNotification publish general notification ke RabbitMQ
func (r *rabbitMQService) PublishNotification(ctx context.Context, payload NotificationPayload) error {
	// Convert payload ke JSON
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal notification payload: %v", err)
	}

	// Declare queue if not exists
	queue, err := r.channel.QueueDeclare(
		"notification_queue", // name
		true,                 // durable
		false,                // delete when unused
		false,                // exclusive
		false,                // no-wait
		nil,                  // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare notification queue: %v", err)
	}

	// Publish ke notification queue langsung (tanpa exchange)
	err = r.channel.Publish(
		"",         // exchange (empty for default)
		queue.Name, // routing key (queue name)
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish notification message: %v", err)
	}

	log.Printf("Notification message published for user %d: %s", payload.UserID, payload.Type)
	return nil
}

// Close menutup koneksi RabbitMQ
func (r *rabbitMQService) Close() error {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}

// declareExchanges tidak diperlukan lagi karena menggunakan queue langsung
