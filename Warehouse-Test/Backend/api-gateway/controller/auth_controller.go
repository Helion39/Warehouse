package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"warehouse-project-go/api-gateway/middleware"

	"github.com/gofiber/fiber/v2"
)

// AuthController menangani authentication requests
type AuthController struct {
	userServiceURL string
	jwtConfig      middleware.JWTConfig
}

// LoginRequest request untuk login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse response dari user service
type LoginResponse struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Roles  string `json:"roles"`
}

// UserServiceResponse response wrapper dari user service
type UserServiceResponse struct {
	Data struct {
		UserID uint     `json:"user_id"`
		Email  string   `json:"email"`
		Role   []string `json:"roles"`
	} `json:"data"`
}

// AuthResponse response untuk client
type AuthResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    uint   `json:"id"`
		Email string `json:"email"`
		Roles string `json:"roles"`
	} `json:"user"`
}

// NewAuthController membuat instance baru dari AuthController
func NewAuthController(userServiceURL string, jwtConfig middleware.JWTConfig) *AuthController {
	return &AuthController{
		userServiceURL: userServiceURL,
		jwtConfig:      jwtConfig,
	}
}

// Login menangani request login
func (ac *AuthController) Login(c *fiber.Ctx) error {
	var loginReq LoginRequest
	if err := c.BodyParser(&loginReq); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Bad Request",
			"message": "Invalid request body",
		})
	}

	// Validate required fields
	if loginReq.Email == "" || loginReq.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Bad Request",
			"message": "Email and password are required",
		})
	}

	// Forward request ke user service
	loginResp, err := ac.forwardLoginRequest(loginReq)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to authenticate user",
		})
	}

	// Generate JWT token
	token, err := middleware.GenerateJWT(
		loginResp.UserID,
		loginResp.Email,
		loginResp.Roles,
		ac.jwtConfig,
	)
	if err != nil {
		log.Printf("Error generating JWT: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to generate token",
		})
	}

	// Return response
	response := AuthResponse{
		Token: token,
		User: struct {
			ID    uint   `json:"id"`
			Email string `json:"email"`
			Roles string `json:"roles"`
		}{
			ID:    loginResp.UserID,
			Email: loginResp.Email,
			Roles: loginResp.Roles,
		},
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Login successful",
		"data":    response,
	})
}

// RefreshToken menangani refresh token
func (ac *AuthController) RefreshToken(c *fiber.Ctx) error {
	// Get current user from context (set by JWT middleware)
	userID := c.Locals("user_id")
	userEmail := c.Locals("user_email")
	userRoles := c.Locals("user_roles")

	if userID == nil || userEmail == nil || userRoles == nil {
		return c.Status(401).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "Invalid token",
		})
	}

	// Generate new JWT token
	token, err := middleware.GenerateJWT(
		userID.(uint),
		userEmail.(string),
		userRoles.(string),
		ac.jwtConfig,
	)
	if err != nil {
		log.Printf("Error generating JWT: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": "Failed to generate token",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Token refreshed successfully",
		"data": fiber.Map{
			"token": token,
		},
	})
}

// forwardLoginRequest mengirim request login ke user service
func (ac *AuthController) forwardLoginRequest(loginReq LoginRequest) (*LoginResponse, error) {
	// Prepare request body
	reqBody, err := json.Marshal(loginReq)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", ac.userServiceURL+"/api/v1/auth/login", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")
	req.Header.Set("X-Internal-Request", "true")

	// Make request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, err
	}

	// Parse response dari user service
	var userServiceResp UserServiceResponse
	if err := json.Unmarshal(respBody, &userServiceResp); err != nil {
		return nil, err
	}

	// Convert ke format yang diharapkan API Gateway
	// Join semua roles menjadi string dengan separator koma
	rolesStr := ""
	if len(userServiceResp.Data.Role) > 0 {
		rolesStr = userServiceResp.Data.Role[0]
		for i := 1; i < len(userServiceResp.Data.Role); i++ {
			rolesStr += "," + userServiceResp.Data.Role[i]
		}
	}

	loginResp := LoginResponse{
		UserID: userServiceResp.Data.UserID,
		Email:  userServiceResp.Data.Email,
		Roles:  rolesStr,
	}

	return &loginResp, nil
}
