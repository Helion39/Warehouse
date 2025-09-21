package app

import (
	"context"
	"warehouse-project-go/warehouse-service/configs"
	"warehouse-project-go/warehouse-service/controller"
	"warehouse-project-go/warehouse-service/database"
	"warehouse-project-go/warehouse-service/pkg/httpclient"
	"warehouse-project-go/warehouse-service/pkg/rabbitmq"
	"warehouse-project-go/warehouse-service/pkg/redis"
	"warehouse-project-go/warehouse-service/pkg/storage"
	"warehouse-project-go/warehouse-service/repository"
	"warehouse-project-go/warehouse-service/usecase"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	WarehouseController controller.WarehouseControllerInterface
	UploadController    controller.UploadControllerInterface
	FileUploadHelper    *storage.FileUploadHelper
	RabbitMQConsumer    *rabbitmq.RabbitMQConsumer
}

func BuildContainer() *Container {
	cfg := configs.NewConfig()
	db, err := database.ConnectionPostgres(*cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Supabase storage
	supabaseStorage, err := storage.NewSupabaseStorage(cfg.Storage.URL, cfg.Storage.Key)
	if err != nil {
		log.Errorw("Failed to initialize Supabase storage", "error", err)
		return nil
	}

	// Initialize file upload helper
	fileUploadHelper := storage.NewFileUploadHelper(supabaseStorage, cfg.Storage.Bucket)

	// Initialize upload controller
	uploadController := controller.NewUploadController(fileUploadHelper)

	// Initialize Redis client
	redisClient := redis.NewRedisClient(cfg.Redis.Host, cfg.Redis.Port)

	// Initialize RabbitMQ Consumer
	warehouseRepository := repository.NewWarehouseRepository(db.DB)
	rabbitMQConsumer, err := rabbitmq.NewRabbitMQConsumer(cfg.RabbitMQ.URL(), warehouseRepository)
	if err != nil {
		log.Warnf("RabbitMQ not available: %v", err)
		rabbitMQConsumer = nil
	}

	// Test Redis connection
	if err := redisClient.Ping(context.Background()); err != nil {
		log.Warnf("Redis not available, using direct API calls: %v", err)
		// Fallback to direct product client without caching
		productClient := httpclient.NewProductClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer)
		warehouseUsecase := usecase.NewWarehouseUsecase(warehouseRepository, productClient)
		warehouseController := controller.NewWarehouseController(warehouseUsecase)

		return &Container{
			WarehouseController: warehouseController,
			UploadController:    uploadController,
			FileUploadHelper:    fileUploadHelper,
			RabbitMQConsumer:    rabbitMQConsumer,
		}
	}

	// Initialize cached product client
	cachedProductClient := httpclient.NewCachedProductClient(
		cfg.Services.APIGatewayURL,
		cfg.Services.JWTSecretKey,
		cfg.Services.JWTIssuer,
		redisClient,
	)

	warehouseUsecase := usecase.NewWarehouseUsecase(warehouseRepository, cachedProductClient)
	warehouseController := controller.NewWarehouseController(warehouseUsecase)

	return &Container{
		WarehouseController: warehouseController,
		UploadController:    uploadController,
		FileUploadHelper:    fileUploadHelper,
		RabbitMQConsumer:    rabbitMQConsumer,
	}
}
