package app

import (
	"warehouse-project-go/transaction-service/configs"
	"warehouse-project-go/transaction-service/controller"
	"warehouse-project-go/transaction-service/database"
	"warehouse-project-go/transaction-service/pkg/httpclient"
	"warehouse-project-go/transaction-service/pkg/midtrans"
	"warehouse-project-go/transaction-service/pkg/rabbitmq"
	"warehouse-project-go/transaction-service/repository"
	"warehouse-project-go/transaction-service/usecase"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	DashboardController   controller.DashboardControllerInterface
	TransactionController controller.TransactionControllerInterface
}

func BuildContainer() *Container {
	cfg := configs.NewConfig()

	// Database connection
	db, err := database.ConnectionPostgres(*cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Repository
	transactionRepository := repository.NewTransactionRepository(db.DB)

	// HTTP Clients
	merchantClient := httpclient.NewMerchantClient(cfg.Services.APIGatewayURL)
	userClient := httpclient.NewUserClient(cfg.Services.APIGatewayURL)
	productClient := httpclient.NewProductClient(cfg.Services.APIGatewayURL)

	// RabbitMQ Client
	rabbitMQClient, err := rabbitmq.NewRabbitMQClient(cfg.RabbitMQ.URL())
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	// Midtrans Service
	midtransService := midtrans.NewMidtransService(
		cfg.Midtrans.ServerKey,
		cfg.Midtrans.ClientKey,
		cfg.Midtrans.MerchantID,
		cfg.Midtrans.IsProduction,
	)

	// Use Cases
	dashboardUsecase := usecase.NewDashboardUsecase(
		transactionRepository,
		merchantClient,
		userClient,
	)

	transactionUsecase := usecase.NewTransactionUsecase(transactionRepository, merchantClient, productClient, rabbitMQClient)

	// Controllers
	dashboardController := controller.NewDashboardController(dashboardUsecase)
	transactionController := controller.NewTransactionController(transactionUsecase, midtransService)

	return &Container{
		DashboardController:   dashboardController,
		TransactionController: transactionController,
	}
}
