package httpclient

import (
	"context"
)

// WarehouseClientInterface adalah interface untuk warehouse client
type WarehouseClientInterface interface {
	GetWarehouseByID(ctx context.Context, warehouseID uint) (*WarehouseResponse, error)
	GetWarehousesByIDs(ctx context.Context, warehouseIDs []uint) ([]WarehouseResponse, error)
	GetWarehouseProductStock(ctx context.Context, warehouseID, productID uint) (*WarehouseProductStockResponse, error)
	HealthCheck(ctx context.Context) error
}
