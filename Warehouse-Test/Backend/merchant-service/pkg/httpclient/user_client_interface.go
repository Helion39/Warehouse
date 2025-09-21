package httpclient

import (
	"context"
)

// UserClientInterface adalah interface untuk user client
type UserClientInterface interface {
	GetUserByID(ctx context.Context, userID uint) (*UserResponse, error)
	GetUsersByIDs(ctx context.Context, userIDs []uint) ([]UserResponse, error)
	HealthCheck(ctx context.Context) error
}
