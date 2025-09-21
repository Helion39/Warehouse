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
	ConsumeEmail(ctx context.Context, emailService EmailServiceInterface) error
	ConsumeNotification(ctx context.Context) error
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

	return &rabbitMQService{
		conn:    conn,
		channel: channel,
		config:  config,
	}, nil
}

// ConsumeEmail consume email messages dari RabbitMQ
func (r *rabbitMQService) ConsumeEmail(ctx context.Context, emailService EmailServiceInterface) error {
	// Consume messages
	msgs, err := r.channel.Consume(
		"email_queue", // queue
		"",            // consumer
		false,         // auto-ack (false untuk manual ack)
		false,         // exclusive
		false,         // no-local
		false,         // no-wait
		nil,           // args
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %v", err)
	}

	log.Printf("Email consumer started. Waiting for messages...")

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Printf("Email consumer context cancelled")
				return
			case msg := <-msgs:
				var emailPayload EmailPayload
				if err := json.Unmarshal(msg.Body, &emailPayload); err != nil {
					log.Printf("Failed to unmarshal email payload: %v", err)
					log.Printf("Raw message body: %s", string(msg.Body))
					msg.Nack(false, false)
					continue
				}

				log.Printf("Received email message for user %d: %s", emailPayload.UserID, emailPayload.Type)
				log.Printf("Email payload: %+v", emailPayload)

				// Process email berdasarkan type
				var err error
				switch emailPayload.Type {
				case "welcome", "welcome_email":
					err = emailService.SendWelcomeEmail(ctx, emailPayload)
				case "reset_password":
					err = emailService.SendResetPasswordEmail(ctx, emailPayload)
				default:
					log.Printf("Unknown email type: %s", emailPayload.Type)
					msg.Nack(false, false)
					continue
				}

				if err != nil {
					log.Printf("Failed to send email: %v", err)
					msg.Nack(false, true) // requeue
				} else {
					log.Printf("Email sent successfully for user %d", emailPayload.UserID)
					msg.Ack(false)
				}
			}
		}
	}()

	return nil
}

// ConsumeNotification consume notification messages dari RabbitMQ
func (r *rabbitMQService) ConsumeNotification(ctx context.Context) error {
	// Declare queue untuk notification
	q, err := r.channel.QueueDeclare(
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

	// Tidak perlu bind ke exchange karena menggunakan queue langsung

	// Consume messages
	msgs, err := r.channel.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack (false untuk manual ack)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %v", err)
	}

	log.Printf("Notification consumer started. Waiting for messages...")

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Printf("Notification consumer context cancelled")
				return
			case msg := <-msgs:
				var notificationPayload NotificationPayload
				if err := json.Unmarshal(msg.Body, &notificationPayload); err != nil {
					log.Printf("Failed to unmarshal notification payload: %v", err)
					log.Printf("Raw message body: %s", string(msg.Body))
					msg.Nack(false, false)
					continue
				}

				log.Printf("Received notification for user %d: %s", notificationPayload.UserID, notificationPayload.Type)

				// Process notification (bisa disimpan ke database atau dikirim ke push notification)
				// Untuk sekarang hanya log saja
				log.Printf("Processing notification: %s - %s", notificationPayload.Type, notificationPayload.Message)

				msg.Ack(false)
			}
		}
	}()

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
