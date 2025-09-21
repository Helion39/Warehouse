package httpclient

import (
	"context"
	"fmt"
	"time"

	"warehouse-project-go/merchant-service/pkg/redis"

	"github.com/gofiber/fiber/v2/log"
)

// CachedWarehouseClient adalah wrapper untuk WarehouseClient dengan Redis caching
type CachedWarehouseClient struct {
	client *WarehouseClient
	redis  *redis.RedisClient
	ttl    time.Duration
}

// NewCachedWarehouseClient membuat instance baru dari CachedWarehouseClient
func NewCachedWarehouseClient(apiGatewayURL, jwtSecretKey, jwtIssuer string, redisClient *redis.RedisClient) *CachedWarehouseClient {
	return &CachedWarehouseClient{
		client: NewWarehouseClient(apiGatewayURL, jwtSecretKey, jwtIssuer),
		redis:  redisClient,
		ttl:    1 * time.Hour, // Cache untuk 1 jam
	}
}

// generateCacheKey menghasilkan key untuk Redis cache
func (cwc *CachedWarehouseClient) generateCacheKey(prefix string, id uint) string {
	return fmt.Sprintf("warehouse:%s:%d", prefix, id)
}

// generateCacheKeyMultiple menghasilkan key untuk multiple warehouses
func (cwc *CachedWarehouseClient) generateCacheKeyMultiple(prefix string, ids []uint) string {
	key := fmt.Sprintf("warehouses:%s:", prefix)
	for _, id := range ids {
		key += fmt.Sprintf("%d,", id)
	}
	return key[:len(key)-1] // Remove trailing comma
}

// GetWarehouseByID mengambil warehouse dari cache atau API
func (cwc *CachedWarehouseClient) GetWarehouseByID(ctx context.Context, warehouseID uint) (*WarehouseResponse, error) {
	cacheKey := cwc.generateCacheKey("single", warehouseID)

	// Coba ambil dari cache dulu
	var cachedWarehouse WarehouseResponse
	err := cwc.redis.Get(ctx, cacheKey, &cachedWarehouse)
	if err == nil {
		log.Infof("[CachedWarehouseClient] Cache hit for warehouse %d", warehouseID)
		return &cachedWarehouse, nil
	}

	// Cache miss, ambil dari API
	log.Infof("[CachedWarehouseClient] Cache miss for warehouse %d, fetching from API", warehouseID)
	warehouse, err := cwc.client.GetWarehouseByID(ctx, warehouseID)
	if err != nil {
		log.Errorf("[CachedWarehouseClient] Failed to get warehouse %d from API: %v", warehouseID, err)
		return nil, err
	}

	// Simpan ke cache
	err = cwc.redis.Set(ctx, cacheKey, warehouse, cwc.ttl)
	if err != nil {
		log.Warnf("[CachedWarehouseClient] Failed to cache warehouse %d: %v", warehouseID, err)
		// Don't return error, just log warning
	} else {
		log.Infof("[CachedWarehouseClient] Successfully cached warehouse %d", warehouseID)
	}

	return warehouse, nil
}

// GetWarehousesByIDs mengambil multiple warehouses dari cache atau API
func (cwc *CachedWarehouseClient) GetWarehousesByIDs(ctx context.Context, warehouseIDs []uint) ([]WarehouseResponse, error) {
	if len(warehouseIDs) == 0 {
		return []WarehouseResponse{}, nil
	}

	// Jika hanya satu warehouse, gunakan single warehouse method
	if len(warehouseIDs) == 1 {
		warehouse, err := cwc.GetWarehouseByID(ctx, warehouseIDs[0])
		if err != nil {
			return nil, err
		}
		return []WarehouseResponse{*warehouse}, nil
	}

	cacheKey := cwc.generateCacheKeyMultiple("multiple", warehouseIDs)

	// Coba ambil dari cache dulu
	var cachedWarehouses []WarehouseResponse
	err := cwc.redis.Get(ctx, cacheKey, &cachedWarehouses)
	if err == nil {
		log.Infof("[CachedWarehouseClient] Cache hit for %d warehouses", len(cachedWarehouses))
		return cachedWarehouses, nil
	}

	// Cache miss, ambil dari API
	log.Infof("[CachedWarehouseClient] Cache miss for %d warehouses, fetching from API", len(warehouseIDs))
	warehouses, err := cwc.client.GetWarehousesByIDs(ctx, warehouseIDs)
	if err != nil {
		log.Errorf("[CachedWarehouseClient] Failed to get warehouses from API: %v", err)
		return nil, err
	}

	// Simpan ke cache
	err = cwc.redis.Set(ctx, cacheKey, warehouses, cwc.ttl)
	if err != nil {
		log.Warnf("[CachedWarehouseClient] Failed to cache warehouses: %v", err)
		// Don't return error, just log warning
	} else {
		log.Infof("[CachedWarehouseClient] Successfully cached %d warehouses", len(warehouses))
	}

	return warehouses, nil
}

// HealthCheck melakukan health check ke API Gateway
func (cwc *CachedWarehouseClient) HealthCheck(ctx context.Context) error {
	return cwc.client.HealthCheck(ctx)
}

// InvalidateCache menghapus cache untuk warehouse tertentu
func (cwc *CachedWarehouseClient) InvalidateCache(ctx context.Context, warehouseID uint) error {
	cacheKey := cwc.generateCacheKey("single", warehouseID)
	err := cwc.redis.Delete(ctx, cacheKey)
	if err != nil {
		log.Errorf("[CachedWarehouseClient] Failed to invalidate cache for warehouse %d: %v", warehouseID, err)
		return err
	}
	log.Infof("[CachedWarehouseClient] Successfully invalidated cache for warehouse %d", warehouseID)
	return nil
}

// InvalidateMultipleCache menghapus cache untuk multiple warehouses
func (cwc *CachedWarehouseClient) InvalidateMultipleCache(ctx context.Context, warehouseIDs []uint) error {
	cacheKey := cwc.generateCacheKeyMultiple("multiple", warehouseIDs)
	err := cwc.redis.Delete(ctx, cacheKey)
	if err != nil {
		log.Errorf("[CachedWarehouseClient] Failed to invalidate cache for warehouses: %v", err)
		return err
	}
	log.Infof("[CachedWarehouseClient] Successfully invalidated cache for %d warehouses", len(warehouseIDs))
	return nil
}

// GetWarehouseProductStock mengambil stock warehouse product dari cache atau API
func (cwc *CachedWarehouseClient) GetWarehouseProductStock(ctx context.Context, warehouseID, productID uint) (*WarehouseProductStockResponse, error) {
	cacheKey := fmt.Sprintf("warehouse:stock:%d:%d", warehouseID, productID)

	// Coba ambil dari cache dulu
	var cachedStock WarehouseProductStockResponse
	err := cwc.redis.Get(ctx, cacheKey, &cachedStock)
	if err == nil {
		log.Infof("[CachedWarehouseClient] Cache hit for warehouse product stock %d/%d", warehouseID, productID)
		return &cachedStock, nil
	}

	// Cache miss, ambil dari API
	log.Infof("[CachedWarehouseClient] Cache miss for warehouse product stock %d/%d, fetching from API", warehouseID, productID)
	stock, err := cwc.client.GetWarehouseProductStock(ctx, warehouseID, productID)
	if err != nil {
		log.Errorf("[CachedWarehouseClient] Failed to get warehouse product stock %d/%d from API: %v", warehouseID, productID, err)
		return nil, err
	}

	// Simpan ke cache dengan TTL yang lebih pendek untuk stock data
	stockTTL := 5 * time.Minute // Stock data cache lebih pendek
	err = cwc.redis.Set(ctx, cacheKey, stock, stockTTL)
	if err != nil {
		log.Warnf("[CachedWarehouseClient] Failed to cache warehouse product stock %d/%d: %v", warehouseID, productID, err)
		// Don't return error, just log warning
	} else {
		log.Infof("[CachedWarehouseClient] Successfully cached warehouse product stock %d/%d", warehouseID, productID)
	}

	return stock, nil
}
