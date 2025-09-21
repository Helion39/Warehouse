package usecase

import (
	"context"
	"warehouse-project-go/notification-service/controller/request"
	"warehouse-project-go/notification-service/service"
)

type EmailUseCase struct {
	emailService service.EmailServiceInterface
}

func NewEmailUseCase(emailService service.EmailServiceInterface) *EmailUseCase {
	return &EmailUseCase{
		emailService: emailService,
	}
}

// SendEmail mengirim email custom
func (u *EmailUseCase) SendEmail(ctx context.Context, req request.SendEmailRequest) error {
	return u.emailService.SendCustomEmail(ctx, req.To, req.Subject, req.Body)
}

// SendWelcomeEmail mengirim email welcome
func (u *EmailUseCase) SendWelcomeEmail(ctx context.Context, req request.SendWelcomeEmailRequest) error {
	payload := service.EmailPayload{
		Email:    req.Email,
		Password: req.Password,
		Type:     "welcome",
		UserID:   req.UserID,
		Name:     req.Name,
	}

	return u.emailService.SendWelcomeEmail(ctx, payload)
}
