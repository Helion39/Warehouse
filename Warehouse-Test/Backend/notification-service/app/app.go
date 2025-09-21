package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
	"warehouse-project-go/notification-service/configs"
	"warehouse-project-go/notification-service/database"
	"warehouse-project-go/notification-service/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	zerolog "github.com/rs/zerolog/log"
)

func RunServer() {
	cfg := configs.NewConfig()
	_, err := database.ConnectionPostgres(*cfg)
	if err != nil {
		log.Errorw("Failed to connect to database", "error", err)
		return
	}

	// Initialize RabbitMQ service
	rabbitMQConfig := service.RabbitMQConfig{
		Host:     cfg.RabbitMQ.Host,
		Port:     cfg.RabbitMQ.Port,
		User:     cfg.RabbitMQ.User,
		Password: cfg.RabbitMQ.Password,
	}

	rabbitMQService, err := service.NewRabbitMQService(rabbitMQConfig)
	if err != nil {
		log.Errorw("Failed to connect to RabbitMQ", "error", err)
		return
	}
	defer rabbitMQService.Close()

	// Initialize email service
	emailService := service.NewEmailService(cfg.Email)

	// Start RabbitMQ consumers in background
	consumerCtx, consumerCancel := context.WithCancel(context.Background())
	defer consumerCancel()

	// Start email consumer
	err = rabbitMQService.ConsumeEmail(consumerCtx, emailService)
	if err != nil {
		log.Errorw("Failed to start email consumer", "error", err)
	}

	// Start notification consumer
	err = rabbitMQService.ConsumeNotification(consumerCtx)
	if err != nil {
		log.Errorw("Failed to start notification consumer", "error", err)
	}

	zerolog.Printf("RabbitMQ consumers started successfully")

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			zerolog.Printf("Error: %v", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		},
	})
	app.Use(cors.New())
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${ip} ${status} - ${latency} ${method} ${path}\n",
	}))

	container := BuildContainer(rabbitMQService, emailService)
	SetupRoutes(app, container)

	port := cfg.App.AppPort
	if port == "" {
		port = os.Getenv("APP_PORT")
		if port == "" {
			log.Fatalf("Server port not specified")
		}
	}
	zerolog.Printf("Starting notification service on port: %s", port)

	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	zerolog.Printf("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("Error during shutdown: %v", err)
	}
	zerolog.Printf("Server shutdown complete")
}
