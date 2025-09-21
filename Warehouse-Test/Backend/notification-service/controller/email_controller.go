package controller

import (
	"warehouse-project-go/notification-service/controller/request"
	"warehouse-project-go/notification-service/controller/response"
	"warehouse-project-go/notification-service/usecase"

	"github.com/gofiber/fiber/v2"
)

type EmailController struct {
	emailUseCase *usecase.EmailUseCase
}

func NewEmailController(emailUseCase *usecase.EmailUseCase) *EmailController {
	return &EmailController{
		emailUseCase: emailUseCase,
	}
}

// SendEmail mengirim email custom
func (c *EmailController) SendEmail(ctx *fiber.Ctx) error {
	var req request.SendEmailRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(response.ErrorResponse{
			Status:  "error",
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := c.emailUseCase.SendEmail(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
			Status:  "error",
			Message: "Failed to send email",
			Error:   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(response.SuccessResponse{
		Status:  "success",
		Message: "Email sent successfully",
	})
}

// SendWelcomeEmail mengirim email welcome
func (c *EmailController) SendWelcomeEmail(ctx *fiber.Ctx) error {
	var req request.SendWelcomeEmailRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(response.ErrorResponse{
			Status:  "error",
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	err := c.emailUseCase.SendWelcomeEmail(ctx.Context(), req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
			Status:  "error",
			Message: "Failed to send welcome email",
			Error:   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(response.SuccessResponse{
		Status:  "success",
		Message: "Welcome email sent successfully",
	})
}
