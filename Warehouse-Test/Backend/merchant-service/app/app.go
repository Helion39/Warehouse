package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
	"warehouse-project-go/merchant-service/configs"
	"warehouse-project-go/merchant-service/database"
	middlewareGateway "warehouse-project-go/merchant-service/middleware"
	"warehouse-project-go/merchant-service/pkg/rabbitmq"
	"warehouse-project-go/merchant-service/repository"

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

	// Tambahkan middleware untuk validasi API Gateway
	app.Use(middlewareGateway.GatewayAuth())

	container := BuildContainer()
	SetupRoutes(app, container)

	// Initialize RabbitMQ consumer for stock events
	db, err := database.ConnectionPostgres(*cfg)
	if err != nil {
		log.Errorw("Failed to connect to database", "error", err)
		return
	}

	merchantProductRepository := repository.NewMerchantProductRepository(db.DB)
	stockConsumer, err := rabbitmq.NewStockConsumer(cfg.RabbitMQ.URL(), merchantProductRepository)
	if err != nil {
		log.Warnf("Failed to initialize RabbitMQ consumer: %v", err)
	} else {
		// Start consuming stock events in background
		go func() {
			ctx := context.Background()
			if err := stockConsumer.StartConsuming(ctx); err != nil {
				log.Errorf("Stock consumer error: %v", err)
			}
		}()
		log.Info("RabbitMQ stock consumer started")
	}

	port := cfg.App.AppPort
	if port == "" {
		port = os.Getenv("APP_PORT")
		if port == "" {
			log.Fatalf("Server port not specified")
		}
	}
	zerolog.Printf("Starting server on port: %s", port)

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
