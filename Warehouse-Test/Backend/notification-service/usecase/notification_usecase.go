package usecase

import (
	"warehouse-project-go/notification-service/service"
)

type NotificationUseCase struct {
	rabbitMQService service.RabbitMQServiceInterface
}

func NewNotificationUseCase(rabbitMQService service.RabbitMQServiceInterface) *NotificationUseCase {
	return &NotificationUseCase{
		rabbitMQService: rabbitMQService,
	}
}

// SendNotification mengirim notification melalui RabbitMQ
// func (u *NotificationUseCase) SendNotification(ctx context.Context, req request.SendNotificationRequest) error {
// 	payload := service.NotificationPayload{
// 		UserID:  req.UserID,
// 		Type:    req.Type,
// 		Message: req.Message,
// 		Data:    req.Data,
// 	}

// 	return u.rabbitMQService.PublishNotification(ctx, payload)
// }
