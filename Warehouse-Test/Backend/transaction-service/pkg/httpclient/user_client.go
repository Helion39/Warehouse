package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// UserClientInterface defines the interface for user service client
type UserClientInterface interface {
	GetUserByID(ctx context.Context, userID uint, jwtToken string) (*User, error)
}

// User represents user data
type User struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	RoleName string `json:"role_name"`
}

// Role represents role data
type Role struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// UserClient implements UserClientInterface
type UserClient struct {
	apiGatewayURL string
	httpClient    *http.Client
}

// NewUserClient creates a new user client
func NewUserClient(apiGatewayURL string) UserClientInterface {
	return &UserClient{
		apiGatewayURL: apiGatewayURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetUserByID gets a specific user by ID
func (uc *UserClient) GetUserByID(ctx context.Context, userID uint, jwtToken string) (*User, error) {
	url := fmt.Sprintf("%s/api/v1/users/%d", uc.apiGatewayURL, userID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Add required headers for API Gateway
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("X-Internal-Request", "true")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")

	resp, err := uc.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status: %d", resp.StatusCode)
	}

	var response struct {
		Data User `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}
