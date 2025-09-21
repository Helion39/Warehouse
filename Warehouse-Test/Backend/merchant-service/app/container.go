package app

import (
	"context"
	"warehouse-project-go/merchant-service/configs"
	"warehouse-project-go/merchant-service/controller"
	"warehouse-project-go/merchant-service/database"
	"warehouse-project-go/merchant-service/pkg/httpclient"
	"warehouse-project-go/merchant-service/pkg/rabbitmq"
	"warehouse-project-go/merchant-service/pkg/redis"
	"warehouse-project-go/merchant-service/pkg/storage"
	"warehouse-project-go/merchant-service/repository"
	"warehouse-project-go/merchant-service/usecase"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	MerchantController        controller.MerchantControllerInterface
	MerchantProductController controller.MerchantProductControllerInterface
	UploadController          controller.UploadControllerInterface
}

func BuildContainer() *Container {
	cfg := configs.NewConfig()
	db, err := database.ConnectionPostgres(*cfg)
	if err != nil {
		log.Fatalf("[BuildContainer] Failed to connect to database: %v", err)
	}

	// Initialize Redis client
	redisClient := redis.NewRedisClient(cfg.Redis.Host, cfg.Redis.Port)

	// Initialize RabbitMQ service
	rabbitMQService, err := rabbitmq.NewRabbitMQService(cfg.RabbitMQ.URL())
	if err != nil {
		log.Warnf("[BuildContainer] RabbitMQ not available, using direct API calls: %v", err)
		rabbitMQService = nil
	}

	// Initialize storage service
	storageService, err := storage.NewSupabaseStorage(cfg.Storage.URL, cfg.Storage.Key)
	if err != nil {
		log.Errorf("[BuildContainer] Failed to initialize storage service: %v", err)
		return nil
	}

	// Initialize file upload helper
	fileUploadHelper := storage.NewFileUploadHelper(storageService, cfg.Storage.Bucket)

	// Test Redis connection
	if err := redisClient.Ping(context.Background()); err != nil {
		log.Warnf("[BuildContainer] Redis not available, using direct API calls: %v", err)
		// Fallback to direct user client without caching
		userClient := httpclient.NewUserClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer)
		productClient := httpclient.NewProductClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer)
		warehouseClient := httpclient.NewWarehouseClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer)

		merchantRepository := repository.NewMerchantRepository(db.DB)
		merchantProductRepository := repository.NewMerchantProductRepository(db.DB)

		merchantUsecase := usecase.NewMerchantUsecase(merchantRepository, userClient, productClient, warehouseClient)
		merchantProductUsecase := usecase.NewMerchantProductUsecase(merchantProductRepository, productClient, warehouseClient, rabbitMQService)

		merchantController := controller.NewMerchantController(merchantUsecase)
		merchantProductController := controller.NewMerchantProductController(merchantProductUsecase)
		uploadController := controller.NewUploadController(fileUploadHelper)

		return &Container{
			MerchantController:        merchantController,
			MerchantProductController: merchantProductController,
			UploadController:          uploadController,
		}
	}

	// Initialize cached clients
	cachedUserClient := httpclient.NewCachedUserClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer, redisClient)
	cachedProductClient := httpclient.NewCachedProductClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer, redisClient)
	cachedWarehouseClient := httpclient.NewCachedWarehouseClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer, redisClient)

	merchantRepository := repository.NewMerchantRepository(db.DB)
	merchantProductRepository := repository.NewMerchantProductRepository(db.DB)

	merchantUsecase := usecase.NewMerchantUsecase(merchantRepository, cachedUserClient, cachedProductClient, cachedWarehouseClient)
	merchantProductUsecase := usecase.NewMerchantProductUsecase(merchantProductRepository, cachedProductClient, cachedWarehouseClient, rabbitMQService)

	merchantController := controller.NewMerchantController(merchantUsecase)
	merchantProductController := controller.NewMerchantProductController(merchantProductUsecase)
	uploadController := controller.NewUploadController(fileUploadHelper)

	return &Container{
		MerchantController:        merchantController,
		MerchantProductController: merchantProductController,
		UploadController:          uploadController,
	}
}
