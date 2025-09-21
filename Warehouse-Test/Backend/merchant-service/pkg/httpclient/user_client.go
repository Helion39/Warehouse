package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"warehouse-project-go/merchant-service/pkg/jwt"

	"github.com/gofiber/fiber/v2/log"
)

type UserClient struct {
	apiGatewayURL string
	jwtSecretKey  string
	jwtIssuer     string
	httpClient    *http.Client
}

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Photo string `json:"photo"`
}

type UserServiceResponse struct {
	Message string       `json:"message"`
	Data    UserResponse `json:"data"`
	Error   string       `json:"error,omitempty"`
}

type UserListResponse struct {
	Message string         `json:"message"`
	Data    []UserResponse `json:"data"`
	Error   string         `json:"error,omitempty"`
}

func NewUserClient(apiGatewayURL, jwtSecretKey, jwtIssuer string) *UserClient {
	return &UserClient{
		apiGatewayURL: apiGatewayURL,
		jwtSecretKey:  jwtSecretKey,
		jwtIssuer:     jwtIssuer,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// generateInternalToken menghasilkan JWT token untuk komunikasi internal
func (uc *UserClient) generateInternalToken() (string, error) {
	config := jwt.JWTConfig{
		SecretKey: uc.jwtSecretKey,
		Issuer:    uc.jwtIssuer,
		Duration:  1 * time.Hour, // Token valid untuk 1 jam
	}

	return jwt.GenerateInternalToken(config)
}

// GetUserByID mengambil data user berdasarkan ID melalui API Gateway
func (uc *UserClient) GetUserByID(ctx context.Context, userID uint) (*UserResponse, error) {
	url := fmt.Sprintf("%s/api/v1/users/%d", uc.apiGatewayURL, userID)

	log.Infof("[UserClient] Getting user by ID: %d from API Gateway: %s", userID, url)

	// Generate internal token
	token, err := uc.generateInternalToken()
	if err != nil {
		log.Errorf("[UserClient] Failed to generate token for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[UserClient] Failed to create request for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := uc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[UserClient] Failed to send request for user %d: %v (duration: %v)", userID, err, duration)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[UserClient] User %d request completed in %v with status %d", userID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[UserClient] Failed to read response body for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[UserClient] User %d request failed with status %d: %s", userID, resp.StatusCode, string(body))
		return nil, fmt.Errorf("user service returned status %d: %s", resp.StatusCode, string(body))
	}

	var userResp UserServiceResponse
	if err := json.Unmarshal(body, &userResp); err != nil {
		log.Errorf("[UserClient] Failed to unmarshal response for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[UserClient] Successfully retrieved user %d: %s", userID, userResp.Data.Name)
	return &userResp.Data, nil
}

// GetUsersByIDs mengambil multiple users berdasarkan array ID melalui API Gateway
func (uc *UserClient) GetUsersByIDs(ctx context.Context, userIDs []uint) ([]UserResponse, error) {
	if len(userIDs) == 0 {
		log.Infof("[UserClient] No user IDs provided, returning empty result")
		return []UserResponse{}, nil
	}

	log.Infof("[UserClient] Getting %d users by IDs: %v", len(userIDs), userIDs)

	// Jika hanya satu user, gunakan endpoint single user
	if len(userIDs) == 1 {
		user, err := uc.GetUserByID(ctx, userIDs[0])
		if err != nil {
			return nil, err
		}
		return []UserResponse{*user}, nil
	}

	// Untuk multiple users, kita akan menggunakan multiple single requests
	var users []UserResponse
	var failedIDs []uint

	for _, id := range userIDs {
		user, err := uc.GetUserByID(ctx, id)
		if err != nil {
			// Log error tapi lanjutkan dengan users yang berhasil diambil
			log.Warnf("[UserClient] Failed to get user %d: %v", id, err)
			failedIDs = append(failedIDs, id)
			continue
		}
		users = append(users, *user)
	}

	if len(failedIDs) > 0 {
		log.Warnf("[UserClient] Failed to get %d users: %v", len(failedIDs), failedIDs)
	}

	log.Infof("[UserClient] Successfully retrieved %d out of %d users", len(users), len(userIDs))
	return users, nil
}

// HealthCheck melakukan health check ke API Gateway
func (uc *UserClient) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", uc.apiGatewayURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := uc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send health check request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API Gateway health check failed with status %d", resp.StatusCode)
	}

	return nil
}
