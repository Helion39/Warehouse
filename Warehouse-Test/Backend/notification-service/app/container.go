package app

import (
	"warehouse-project-go/notification-service/controller"
	"warehouse-project-go/notification-service/service"
	"warehouse-project-go/notification-service/usecase"
)

type Container struct {
	NotificationController *controller.NotificationController
	EmailController        *controller.EmailController
	NotificationUseCase    *usecase.NotificationUseCase
	EmailUseCase           *usecase.EmailUseCase
	RabbitMQService        service.RabbitMQServiceInterface
	EmailService           service.EmailServiceInterface
}

func BuildContainer(rabbitMQService service.RabbitMQServiceInterface, emailService service.EmailServiceInterface) *Container {
	// Use cases
	notificationUseCase := usecase.NewNotificationUseCase(rabbitMQService)
	emailUseCase := usecase.NewEmailUseCase(emailService)

	// Controllers
	notificationController := controller.NewNotificationController(notificationUseCase)
	emailController := controller.NewEmailController(emailUseCase)

	return &Container{
		NotificationController: notificationController,
		EmailController:        emailController,
		NotificationUseCase:    notificationUseCase,
		EmailUseCase:           emailUseCase,
		RabbitMQService:        rabbitMQService,
		EmailService:           emailService,
	}
}
