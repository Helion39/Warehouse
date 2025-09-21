package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// RoleAuthMiddleware middleware untuk validasi role
func RoleAuthMiddleware(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user roles dari header (akan di-set oleh API Gateway)
		userRolesStr := c.Get("X-User-Roles")
		if userRolesStr == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "User roles not found in request headers",
			})
		}

		// Parse roles string menjadi slice (roles bisa dipisahkan dengan koma atau spasi)
		var userRoles []string
		if strings.Contains(userRolesStr, ",") {
			userRoles = strings.Split(userRolesStr, ",")
		} else {
			userRoles = strings.Fields(userRolesStr)
		}

		// Trim whitespace dari setiap role
		for i, role := range userRoles {
			userRoles[i] = strings.TrimSpace(role)
		}

		// Check if user has required role
		for _, requiredRole := range requiredRoles {
			for _, userRole := range userRoles {
				if strings.EqualFold(userRole, requiredRole) {
					return c.Next()
				}
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "Insufficient permissions. Required roles: " + strings.Join(requiredRoles, ", "),
		})
	}
}

// ManagerAuthMiddleware middleware khusus untuk role Manager
func ManagerAuthMiddleware() fiber.Handler {
	return RoleAuthMiddleware("manager")
}

// KeeperAuthMiddleware middleware khusus untuk role Keeper
func KeeperAuthMiddleware() fiber.Handler {
	return RoleAuthMiddleware("keeper")
}

// ManagerOrKeeperAuthMiddleware middleware untuk role Manager atau Keeper
func ManagerOrKeeperAuthMiddleware() fiber.Handler {
	return RoleAuthMiddleware("manager", "keeper")
}
