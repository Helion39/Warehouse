package app

import (
	"warehouse-project-go/user-service/configs"
	"warehouse-project-go/user-service/controller"
	"warehouse-project-go/user-service/database"
	"warehouse-project-go/user-service/pkg/storage"
	"warehouse-project-go/user-service/repository"
	"warehouse-project-go/user-service/service"
	"warehouse-project-go/user-service/usecase"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	// UserController *controller.UserController
	AuthController   controller.AuthControllerInterface
	RoleController   controller.RoleControllerInterface
	UserController   controller.UserControllerInterface
	UploadController controller.UploadControllerInterface
	FileUploadHelper *storage.FileUploadHelper
}

func BuildContainer() *Container {
	// userRepo := repository.NewUserRepository()
	// userService := service.NewUserService(userRepo)
	// userController := controller.NewUserController(userService)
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

	// Initialize RabbitMQ service
	rabbitMQConfig := service.RabbitMQConfig{
		Host:     cfg.RabbitMQ.Host,
		Port:     cfg.RabbitMQ.Port,
		User:     cfg.RabbitMQ.User,
		Password: cfg.RabbitMQ.Password,
	}

	rabbitMQService, err := service.NewRabbitMQService(rabbitMQConfig)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	// Initialize repositories
	roleRepo := repository.NewRoleRepository(db.DB)
	userRepo := repository.NewUserRepository(db.DB)

	// Initialize usecases
	roleUsecase := usecase.NewRoleUsecase(roleRepo)
	userUsecase := usecase.NewUserUsecase(userRepo, rabbitMQService)

	// Initialize controllers
	authController := controller.NewAuthController(userUsecase)
	roleController := controller.NewRoleController(roleUsecase)
	userController := controller.NewUserController(userUsecase)

	// Initialize upload controller
	uploadController := controller.NewUploadController(fileUploadHelper)

	return &Container{
		AuthController:   authController,
		RoleController:   roleController,
		UserController:   userController,
		UploadController: uploadController,
		FileUploadHelper: fileUploadHelper,
	}
}
