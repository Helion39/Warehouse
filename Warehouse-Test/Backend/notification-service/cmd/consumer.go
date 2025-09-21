package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"warehouse-project-go/notification-service/configs"
	"warehouse-project-go/notification-service/service"

	zerolog "github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var consumerCmd = &cobra.Command{
	Use:   "consumer",
	Short: "Start the RabbitMQ consumer",
	Run: func(cmd *cobra.Command, args []string) {
		runConsumer()
	},
}

func init() {
	rootCmd.AddCommand(consumerCmd)
}

func runConsumer() {
	cfg := configs.NewConfig()

	// Initialize RabbitMQ service
	rabbitMQConfig := service.RabbitMQConfig{
		Host:     cfg.RabbitMQ.Host,
		Port:     cfg.RabbitMQ.Port,
		User:     cfg.RabbitMQ.User,
		Password: cfg.RabbitMQ.Password,
	}

	rabbitMQService, err := service.NewRabbitMQService(rabbitMQConfig)
	if err != nil {
		zerolog.Printf("Failed to connect to RabbitMQ: %v", err)
		return
	}
	defer rabbitMQService.Close()

	// Initialize email service
	emailService := service.NewEmailService(cfg.Email)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start email consumer
	err = rabbitMQService.ConsumeEmail(ctx, emailService)
	if err != nil {
		zerolog.Printf("Failed to start email consumer: %v", err)
		return
	}

	// Start notification consumer
	err = rabbitMQService.ConsumeNotification(ctx)
	if err != nil {
		zerolog.Printf("Failed to start notification consumer: %v", err)
		return
	}

	zerolog.Printf("RabbitMQ consumers started successfully")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	zerolog.Printf("Shutting down consumers...")

	// Cancel context to stop consumers
	cancel()

	zerolog.Printf("Consumers shutdown complete")
}
