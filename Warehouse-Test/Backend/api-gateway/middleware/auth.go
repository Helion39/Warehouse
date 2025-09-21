package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims menyimpan data yang akan di-encode dalam JWT token
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Roles  string `json:"roles"`
	jwt.RegisteredClaims
}

// JWTConfig menyimpan konfigurasi JWT
type JWTConfig struct {
	SecretKey string
	Issuer    string
	Duration  time.Duration
}

// JWTAuthMiddleware middleware untuk validasi JWT token
func JWTAuthMiddleware(config JWTConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip auth untuk public routes
		if isPublicRoute(c.Path()) {
			return c.Next()
		}

		// Get Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Authorization header required",
			})
		}

		// Check Bearer token format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(401).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Invalid token format. Use 'Bearer <token>'",
			})
		}

		// Extract token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Validate token
		claims, err := validateJWT(tokenString, config.SecretKey)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Invalid or expired token",
			})
		}

		// Add user info to context
		c.Locals("user_id", claims.UserID)
		c.Locals("user_email", claims.Email)
		c.Locals("user_roles", claims.Roles)

		return c.Next()
	}
}

// RoleAuthMiddleware middleware untuk validasi role
func RoleAuthMiddleware(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoles := c.Locals("user_roles")
		if userRoles == nil {
			return c.Status(401).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "User context not found",
			})
		}

		roles, ok := userRoles.([]string)
		if !ok {
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Invalid user roles format",
			})
		}

		// Check if user has required role
		for _, requiredRole := range requiredRoles {
			for _, userRole := range roles {
				if userRole == requiredRole {
					return c.Next()
				}
			}
		}

		return c.Status(403).JSON(fiber.Map{
			"error":   "Forbidden",
			"message": "Insufficient permissions",
		})
	}
}

// validateJWT memvalidasi JWT token dan mengembalikan claims
func validateJWT(tokenString, secretKey string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

// GenerateJWT menghasilkan JWT token baru
func GenerateJWT(userID uint, email string, roles string, config JWTConfig) (string, error) {
	claims := &JWTClaims{
		UserID: userID,
		Email:  email,
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.Duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    config.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.SecretKey))
}

// isPublicRoute mengecek apakah route adalah public route
func isPublicRoute(path string) bool {
	publicRoutes := []string{
		"/health",
		"/api/v1/auth/login",
		"/api/v1/auth/refresh",
		"/api/v1/midtrans/callback",
	}

	for _, route := range publicRoutes {
		if strings.HasPrefix(path, route) {
			return true
		}
	}

	return false
}
