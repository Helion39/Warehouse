package httpclient

import (
	"context"
)

// ProductClientInterface adalah interface untuk product client
type ProductClientInterface interface {
	GetProductByID(ctx context.Context, productID uint) (*ProductResponse, error)
	GetProductByBarcode(ctx context.Context, barcode string) (*ProductResponse, error)
	GetProductsByIDs(ctx context.Context, productIDs []uint) ([]ProductResponse, error)
	GetProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]ProductResponse, error)
	HealthCheck(ctx context.Context) error
}
