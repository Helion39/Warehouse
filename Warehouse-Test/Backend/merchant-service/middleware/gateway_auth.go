package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// GatewayAuth middleware untuk memvalidasi bahwa request berasal dari API Gateway
func GatewayAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Cek apakah header X-Internal-Request ada dan bernilai "true"
		internalRequest := c.Get("X-Internal-Request")
		gatewayHeader := c.Get("X-Gateway")

		// Jika header tidak ada atau tidak valid, reject request
		if internalRequest != "true" || gatewayHeader != "warehouse-api-gateway" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "Forbidden",
				"message": "Direct access to service is not allowed. Please use API Gateway.",
				"code":    "DIRECT_ACCESS_FORBIDDEN",
			})
		}

		// Jika valid, lanjutkan ke handler berikutnya
		return c.Next()
	}
}

// OptionalGatewayAuth middleware yang opsional (untuk development)
func OptionalGatewayAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Cek apakah header X-Internal-Request ada dan bernilai "true"
		internalRequest := c.Get("X-Internal-Request")
		gatewayHeader := c.Get("X-Gateway")

		// Jika header tidak ada, log warning tapi tetap lanjutkan
		if internalRequest != "true" || gatewayHeader != "warehouse-api-gateway" {
			// Log warning untuk development
			c.Locals("gateway_warning", "Request not from API Gateway")
		}

		// Lanjutkan ke handler berikutnya
		return c.Next()
	}
}
