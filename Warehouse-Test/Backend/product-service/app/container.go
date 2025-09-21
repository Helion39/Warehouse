package app

import (
	"warehouse-project-go/product-service/configs"
	"warehouse-project-go/product-service/controller"
	"warehouse-project-go/product-service/database"
	"warehouse-project-go/product-service/pkg/httpclient"
	"warehouse-project-go/product-service/pkg/storage"
	"warehouse-project-go/product-service/repository"
	"warehouse-project-go/product-service/usecase"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	CategoryController controller.CategoryControllerInterface
	ProductController  controller.ProductControllerInterface
	UploadController   controller.UploadControllerInterface
	FileUploadHelper   *storage.FileUploadHelper
}

func BuildContainer() *Container {
	cfg := configs.NewConfig()
	db, err := database.ConnectionPostgres(*cfg)
	if err != nil {
		log.Errorw("Failed to connect to database", "error", err)
		return nil
	}

	// Initialize Supabase storage
	supabaseStorage, err := storage.NewSupabaseStorage(cfg.Supabase.URL, cfg.Supabase.Key)
	if err != nil {
		log.Errorw("Failed to initialize Supabase storage", "error", err)
		return nil
	}

	// Initialize file upload helper
	fileUploadHelper := storage.NewFileUploadHelper(supabaseStorage, cfg.Supabase.Bucket)

	// Initialize HTTP clients
	warehouseClient := httpclient.NewWarehouseClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer)
	merchantClient := httpclient.NewMerchantClient(cfg.Services.APIGatewayURL, cfg.Services.JWTSecretKey, cfg.Services.JWTIssuer)

	categoryRepo := repository.NewCategoryRepository(db.DB)
	categoryUsecase := usecase.CategoryUsecase(categoryRepo)
	categoryController := controller.NewCategoryController(categoryUsecase)

	productRepo := repository.NewProductRepository(db.DB)
	productUsecase := usecase.NewProductUsecase(productRepo, warehouseClient, merchantClient)
	productController := controller.NewProductController(productUsecase)

	// Initialize upload controller
	uploadController := controller.NewUploadController(fileUploadHelper)

	return &Container{
		CategoryController: categoryController,
		ProductController:  productController,
		UploadController:   uploadController,
		FileUploadHelper:   fileUploadHelper,
	}
}
