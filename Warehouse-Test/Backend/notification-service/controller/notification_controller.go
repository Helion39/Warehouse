package controller

import (
	"warehouse-project-go/notification-service/usecase"
)

type NotificationController struct {
	notificationUseCase *usecase.NotificationUseCase
}

func NewNotificationController(notificationUseCase *usecase.NotificationUseCase) *NotificationController {
	return &NotificationController{
		notificationUseCase: notificationUseCase,
	}
}
