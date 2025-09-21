package httpclient

import (
	"context"
)

// ProductClientInterface adalah interface untuk product client
type ProductClientInterface interface {
	GetProductByID(ctx context.Context, productID uint, jwtToken string) (*ProductResponse, error)
	GetProductsByIDs(ctx context.Context, productIDs []uint, jwtToken string) ([]ProductResponse, error)
	GetProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string, jwtToken string) ([]ProductResponse, error)
	HealthCheck(ctx context.Context) error
}
