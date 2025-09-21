package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"warehouse-project-go/api-gateway/controller"
	"warehouse-project-go/api-gateway/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	jwtConf "warehouse-project-go/api-gateway/config"
)

// ServiceConfig menyimpan konfigurasi untuk setiap service
type ServiceConfig struct {
	Name string
	URL  string
}

// Config menyimpan semua konfigurasi service
type Config struct {
	Services map[string]ServiceConfig
	Port     string
}

func main() {
	// Load environment variables
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: .env file not found, trying env.example")
		if err := godotenv.Load("env.example"); err != nil {
			log.Println("Warning: env.example file not found, using default configuration")
		}
	}

	// Initialize configuration
	config := loadConfig()
	jwtConfig := jwtConf.LoadJWTConfig()
	redisConfig := jwtConf.LoadRedisConfig()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Warehouse Project API Gateway",
		ServerHeader: "Warehouse-API-Gateway",
	})

	// Initialize rate limiter config
	rateLimiterConfig := middleware.DefaultRateLimiterConfig()

	// Try to use Redis rate limiter, fallback to memory if Redis is not available
	var redisClient *redis.Client
	if redisConfig.Host != "" {
		// Initialize Redis client
		redisClient = jwtConf.NewRedisClient(redisConfig)

		// Test Redis connection
		if err := jwtConf.TestRedisConnection(redisClient); err != nil {
			log.Printf("⚠️  Redis not available, using memory rate limiter: %v", err)
			redisClient = nil
		} else {
			log.Println("✅ Redis connected successfully")
		}
	}

	// Apply rate limiter (Redis or Memory)
	if redisClient != nil {
		// Use Redis rate limiter
		redisRateConfig := middleware.RedisRateLimiterConfig{
			Max:         rateLimiterConfig.GlobalMax,
			Expiration:  rateLimiterConfig.GlobalExpiration,
			RedisClient: redisClient,
		}
		app.Use(middleware.RedisGlobalRateLimiter(redisRateConfig))
		log.Println("✅ Using Redis-based rate limiter")
	} else {
		// Use Memory rate limiter
		app.Use(middleware.GlobalRateLimiter(rateLimiterConfig))
		log.Println("✅ Using Memory-based rate limiter")
	}

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "OK",
			"message": "API Gateway is running",
			"services": fiber.Map{
				"user-service":         config.Services["user"].URL,
				"product-service":      config.Services["product"].URL,
				"merchant-service":     config.Services["merchant"].URL,
				"notification-service": config.Services["notification"].URL,
				"transaction-service":  config.Services["transaction"].URL,
				"midtrans-service":     config.Services["midtrans"].URL,
				"warehouse-service":    config.Services["warehouse"].URL,
				"role-service":         config.Services["role"].URL,
				"assign-role-service":  config.Services["assign-role"].URL,
			},
		})
	})

	// Initialize auth controller
	authController := controller.NewAuthController(config.Services["auth"].URL, jwtConfig)

	// Setup auth routes (public)
	setupAuthRoutes(app, authController, rateLimiterConfig)

	// Setup Midtrans callback route (public - no authentication required)
	setupMidtransCallbackRoute(app, config.Services["midtrans"])

	// Setup protected routes with JWT middleware
	setupProtectedRoutes(app, config, jwtConfig, rateLimiterConfig)

	// Default route for unmatched paths
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(404).JSON(fiber.Map{
			"error":   "Not Found",
			"message": "Service not found",
			"path":    c.Path(),
		})
	})

	// Start server
	log.Printf("🚀 API Gateway starting on port %s", config.Port)
	log.Fatal(app.Listen(":" + config.Port))
}

// loadConfig loads configuration from environment variables
func loadConfig() Config {
	config := Config{
		Port: getEnv("PORT", "8080"),
		Services: map[string]ServiceConfig{
			"user": {
				Name: "user-service",
				URL:  getEnv("USER_SERVICE_URL", "http://localhost:8081"),
			},
			"role": {
				Name: "role-service",
				URL:  getEnv("USER_SERVICE_URL", "http://localhost:8081"),
			},
			"assign-role": {
				Name: "assign-role-service",
				URL:  getEnv("USER_SERVICE_URL", "http://localhost:8081"),
			},
			"auth": {
				Name: "auth-service",
				URL:  getEnv("USER_SERVICE_URL", "http://localhost:8081"),
			},
			"product": {
				Name: "product-service",
				URL:  getEnv("PRODUCT_SERVICE_URL", "http://localhost:8082"),
			},
			"merchant": {
				Name: "merchant-service",
				URL:  getEnv("MERCHANT_SERVICE_URL", "http://localhost:8083"),
			},
			"notification": {
				Name: "notification-service",
				URL:  getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8084"),
			},
			"transaction": {
				Name: "transaction-service",
				URL:  getEnv("TRANSACTION_SERVICE_URL", "http://transaction-service:8085"),
			},
			"midtrans": {
				Name: "midtrans-service",
				URL:  getEnv("TRANSACTION_SERVICE_URL", "http://localhost:8085"),
			},
			"warehouse": {
				Name: "warehouse-service",
				URL:  getEnv("WAREHOUSE_SERVICE_URL", "http://localhost:8086"),
			},
		},
	}

	log.Println("📋 Service Configuration:")
	for name, service := range config.Services {
		log.Printf("  %s: %s", name, service.URL)
	}

	return config
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// setupAuthRoutes sets up authentication routes (public)
func setupAuthRoutes(app *fiber.App, authController *controller.AuthController, rateLimiterConfig middleware.RateLimiterConfig) {
	authGroup := app.Group("/api/v1/auth")

	// Apply auth rate limiter to auth endpoints
	authGroup.Use(middleware.AuthRateLimiter(rateLimiterConfig))

	authGroup.Post("/login", authController.Login)
	authGroup.Post("/refresh", authController.RefreshToken)
}

// setupMidtransCallbackRoute sets up the Midtrans callback route (public)
func setupMidtransCallbackRoute(app *fiber.App, service ServiceConfig) {
	// Midtrans callback endpoint - tidak perlu authentication karena dipanggil oleh Midtrans
	app.Post("/api/v1/midtrans/callback", func(c *fiber.Ctx) error {
		// Construct the full target URL
		fullURL := service.URL + "/api/v1/midtrans/callback"

		log.Printf("Proxying Midtrans callback: %s %s -> %s", c.Method(), c.Path(), fullURL)

		// Create HTTP client
		client := &http.Client{}

		// Read request body
		body := c.Body()

		// Create new request
		req, err := http.NewRequest(c.Method(), fullURL, bytes.NewReader(body))
		if err != nil {
			log.Printf("Error creating request: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to create request",
			})
		}

		// Copy headers
		for key, values := range c.GetReqHeaders() {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}

		// Add gateway headers
		req.Header.Set("X-Gateway", "warehouse-api-gateway")
		req.Header.Set("X-Internal-Request", "true")

		// Make request
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Error making request to %s: %v", fullURL, err)
			return c.Status(502).JSON(fiber.Map{
				"error":   "Bad Gateway",
				"message": "Service unavailable",
				"service": service.URL,
			})
		}
		defer resp.Body.Close()

		// Read response body
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Printf("Error reading response body: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to read response",
			})
		}

		// Copy response headers
		for key, values := range resp.Header {
			for _, value := range values {
				c.Set(key, value)
			}
		}

		// Return response
		return c.Status(resp.StatusCode).Send(respBody)
	})
}

// setupProtectedRoutes sets up protected routes with JWT middleware
func setupProtectedRoutes(app *fiber.App, config Config, jwtConfig middleware.JWTConfig, rateLimiterConfig middleware.RateLimiterConfig) {
	// Apply JWT middleware to all protected routes
	protected := app.Group("/api/v1", middleware.JWTAuthMiddleware(jwtConfig))

	// Apply API rate limiter to all protected routes
	protected.Use(middleware.APIRateLimiter(rateLimiterConfig))

	// User routes
	setupUserRoutes(protected, config.Services["user"])

	// Role routes
	setupRoleRoutes(protected, config.Services["role"])

	// Assign role routes
	setupAssignRoleRoutes(protected, config.Services["assign-role"])

	// Product routes
	setupProductRoutes(protected, config.Services["product"])

	// Merchant routes
	setupMerchantRoutes(protected, config.Services["merchant"])

	// Notification routes
	setupNotificationRoutes(protected, config.Services["notification"])

	// Transaction routes
	setupTransactionRoutes(protected, config.Services["transaction"])

	// Warehouse routes
	setupWarehouseRoutes(protected, config.Services["warehouse"])
}

// setupUserRoutes sets up routes for user service
func setupUserRoutes(router fiber.Router, service ServiceConfig) {
	userGroup := router.Group("/users")

	// Forward all requests to user service
	userGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/users")
	})

	// Handle root users endpoint
	userGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/users")
	})
}

// setupRoleRoutes sets up routes for user service
func setupRoleRoutes(router fiber.Router, service ServiceConfig) {
	roleGroup := router.Group("/roles")

	// Forward all requests to user service with proper path handling
	roleGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/roles")
	})

	// Handle root roles endpoint
	roleGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/roles")
	})
}

// setupAssignRoleRoutes sets up routes for assign role service
func setupAssignRoleRoutes(router fiber.Router, service ServiceConfig) {
	assignRoleGroup := router.Group("/assign-role")

	// Forward all requests to assign role service
	assignRoleGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/assign-role")
	})

	// Handle root assign role endpoint
	assignRoleGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/assign-role")
	})
}

// setupProductRoutes sets up routes for product service
func setupProductRoutes(router fiber.Router, service ServiceConfig) {
	productGroup := router.Group("/products")

	// Forward all requests to product service
	productGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/products")
	})

	// Handle root products endpoint
	productGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/products")
	})

	// Categories routes
	categoryGroup := router.Group("/categories")
	categoryGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/categories")
	})

	// Handle root categories endpoint
	categoryGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/categories")
	})

	// Upload product routes
	uploadProductGroup := router.Group("/upload")
	uploadProductGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/upload")
	})

	// Handle root upload product endpoint
	uploadProductGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/upload")
	})
}

// setupMerchantRoutes sets up routes for merchant service
func setupMerchantRoutes(router fiber.Router, service ServiceConfig) {
	merchantGroup := router.Group("/merchants")

	// Forward all requests to merchant service
	merchantGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/merchants")
	})

	// Handle root merchants endpoint
	merchantGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/merchants")
	})

	// Merchant product routes
	merchantProductGroup := router.Group("/merchant-products")
	merchantProductGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/merchant-products")
	})

	// Handle root merchant products endpoint
	merchantProductGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/merchant-products")
	})

	// Upload routes
	uploadGroup := router.Group("/upload-merchant")
	uploadGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequest(c, service.URL)
	})

	// Handle root upload endpoint
	uploadGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequest(c, service.URL)
	})
}

// setupNotificationRoutes sets up routes for notification service
func setupNotificationRoutes(router fiber.Router, service ServiceConfig) {
	notificationGroup := router.Group("/notifications")

	// Forward all requests to notification service
	notificationGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequest(c, service.URL)
	})

	// Handle root notifications endpoint
	notificationGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequest(c, service.URL)
	})
}

// setupTransactionRoutes sets up routes for transaction service
func setupTransactionRoutes(router fiber.Router, service ServiceConfig) {
	transactionGroup := router.Group("/transactions")

	// Forward all requests to transaction service
	transactionGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/transactions")
	})

	// Handle root transactions endpoint
	transactionGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/transactions")
	})

	// Dashboard routes (read-only) - hanya bisa diakses oleh Manager/Keeper
	dashboardManagerGroup := router.Group("/dashboard/manager")
	dashboardKeeperGroup := router.Group("/dashboard/keeper")

	// Manager dashboard - hanya bisa diakses oleh Manager
	dashboardManagerGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/dashboard/manager")
	})

	// Keeper dashboard - hanya bisa diakses oleh Keeper
	dashboardManagerGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/dashboard/manager")
	})

	// Keeper dashboard - hanya bisa diakses oleh Keeper
	dashboardKeeperGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/dashboard/manager")
	})

	dashboardKeeperGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/dashboard/keeper")
	})
}

// setupWarehouseRoutes sets up routes for warehouse service
func setupWarehouseRoutes(router fiber.Router, service ServiceConfig) {
	warehouseGroup := router.Group("/warehouses")

	// Forward all requests to warehouse service
	warehouseGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/warehouses")
	})

	// Handle root warehouses endpoint
	warehouseGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequestWithPath(c, service.URL, "/api/v1/warehouses")
	})

	// Upload routes
	uploadGroup := router.Group("/upload-warehouse")
	uploadGroup.All("/*", func(c *fiber.Ctx) error {
		return proxyRequest(c, service.URL)
	})

	// Handle root upload endpoint
	uploadGroup.All("/", func(c *fiber.Ctx) error {
		return proxyRequest(c, service.URL)
	})
}

// addUserHeaders menambahkan informasi user ke request headers
func addUserHeaders(req *http.Request, c *fiber.Ctx) {
	if userID := c.Locals("user_id"); userID != nil {
		req.Header.Set("X-User-ID", fmt.Sprintf("%v", userID))
	}
	if userEmail := c.Locals("user_email"); userEmail != nil {
		req.Header.Set("X-User-Email", fmt.Sprintf("%v", userEmail))
	}
	if userRoles := c.Locals("user_roles"); userRoles != nil {
		req.Header.Set("X-User-Roles", fmt.Sprintf("%v", userRoles))
	}
}

// proxyRequestWithPath forwards the request to the target service with specific path handling
func proxyRequestWithPath(c *fiber.Ctx, targetURL string, basePath string) error {
	// Get the full path from the request
	fullPath := c.Path()

	// For roles, we want to forward the complete path structure
	// So /api/v1/roles/1 becomes http://localhost:8081/api/v1/roles/1
	fullURL := targetURL + fullPath

	// Get query parameters from original request
	queryParams := c.Context().QueryArgs().String()
	if queryParams != "" {
		fullURL += "?" + queryParams
	}

	log.Printf("Proxying request: %s %s -> %s", c.Method(), fullPath, fullURL)

	// Create HTTP client
	client := &http.Client{}

	// Read request body
	body := c.Body()

	// Create new request
	req, err := http.NewRequest(c.Method(), fullURL, bytes.NewReader(body))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to create request",
		})
	}

	// Copy headers
	for key, values := range c.GetReqHeaders() {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Add gateway headers
	req.Header.Set("X-Gateway", "warehouse-api-gateway")
	req.Header.Set("X-Internal-Request", "true")

	// Add user information from JWT context
	addUserHeaders(req, c)

	// Make request
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error making request to %s: %v", fullURL, err)
		return c.Status(502).JSON(fiber.Map{
			"error":   "Bad Gateway",
			"message": "Service unavailable",
			"service": targetURL,
		})
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to read response",
		})
	}

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Set(key, value)
		}
	}

	// Return response
	return c.Status(resp.StatusCode).Send(respBody)
}

// proxyRequest forwards the request to the target service
func proxyRequest(c *fiber.Ctx, targetURL string) error {
	// Get the path after the API version
	path := c.Params("*")
	if path == "" {
		path = c.Path()
	}

	// Remove the API version prefix from the path
	path = strings.TrimPrefix(path, "api/v1/")

	// Construct the full target URL - remove double slashes
	fullURL := targetURL
	if !strings.HasSuffix(targetURL, "/") && !strings.HasPrefix(path, "/") {
		fullURL += "/"
	}
	fullURL += path

	// Get query parameters from original request
	queryParams := c.Context().QueryArgs().String()
	if queryParams != "" {
		fullURL += "?" + queryParams
	}

	log.Printf("Proxying request: %s %s -> %s", c.Method(), c.Path(), fullURL)

	// Create HTTP client
	client := &http.Client{}

	// Read request body
	body := c.Body()

	// Create new request
	req, err := http.NewRequest(c.Method(), fullURL, bytes.NewReader(body))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to create request",
		})
	}

	// Copy headers
	for key, values := range c.GetReqHeaders() {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Add gateway headers
	req.Header.Set("X-Gateway", "warehouse-api-gateway")
	req.Header.Set("X-Internal-Request", "true")

	// Add user information from JWT context
	addUserHeaders(req, c)

	// Make request
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error making request to %s: %v", fullURL, err)
		return c.Status(502).JSON(fiber.Map{
			"error":   "Bad Gateway",
			"message": "Service unavailable",
			"service": targetURL,
		})
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to read response",
		})
	}

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Set(key, value)
		}
	}

	// Return response
	return c.Status(resp.StatusCode).Send(respBody)
}
