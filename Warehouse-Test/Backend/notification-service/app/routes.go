package app

import (
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, container *Container) {
	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "notification-service",
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// Notification routes
	_ = api.Group("/notifications")
	// notification.Post("/send", container.NotificationController.SendNotification)
	// notification.Get("/", container.NotificationController.GetNotifications)

	// Email routes
	email := api.Group("/email")
	email.Post("/send", container.EmailController.SendEmail)
	email.Post("/send-welcome", container.EmailController.SendWelcomeEmail)

	// Test routes
	// test := api.Group("/test")
	// test.Post("/publish-email", container.NotificationController.TestPublishEmail)
	// test.Get("/dead-letter-queue", container.NotificationController.GetDeadLetterQueue)
	// test.Post("/retry-dead-letter", container.NotificationController.RetryDeadLetterMessages)
}
