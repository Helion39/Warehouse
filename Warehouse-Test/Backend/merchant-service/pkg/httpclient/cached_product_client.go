package httpclient

import (
	"context"
	"fmt"
	"time"

	"warehouse-project-go/merchant-service/pkg/redis"

	"github.com/gofiber/fiber/v2/log"
)

// CachedProductClient adalah wrapper untuk ProductClient dengan Redis caching
type CachedProductClient struct {
	client *ProductClient
	redis  *redis.RedisClient
	ttl    time.Duration
}

// NewCachedProductClient membuat instance baru dari CachedProductClient
func NewCachedProductClient(apiGatewayURL, jwtSecretKey, jwtIssuer string, redisClient *redis.RedisClient) *CachedProductClient {
	return &CachedProductClient{
		client: NewProductClient(apiGatewayURL, jwtSecretKey, jwtIssuer),
		redis:  redisClient,
		ttl:    1 * time.Hour, // Cache untuk 1 jam
	}
}

// generateCacheKey menghasilkan key untuk Redis cache
func (cpc *CachedProductClient) generateCacheKey(prefix string, id uint) string {
	return fmt.Sprintf("product:%s:%d", prefix, id)
}

// generateCacheKeyMultiple menghasilkan key untuk multiple products
func (cpc *CachedProductClient) generateCacheKeyMultiple(prefix string, ids []uint) string {
	key := fmt.Sprintf("products:%s:", prefix)
	for _, id := range ids {
		key += fmt.Sprintf("%d,", id)
	}
	return key[:len(key)-1] // Remove trailing comma
}

// GetProductByID mengambil product dari cache atau API
func (cpc *CachedProductClient) GetProductByID(ctx context.Context, productID uint) (*ProductResponse, error) {
	cacheKey := cpc.generateCacheKey("single", productID)

	// Coba ambil dari cache dulu
	var cachedProduct ProductResponse
	err := cpc.redis.Get(ctx, cacheKey, &cachedProduct)
	if err == nil {
		log.Infof("[CachedProductClient] Cache hit for product %d", productID)
		return &cachedProduct, nil
	}

	// Cache miss, ambil dari API
	log.Infof("[CachedProductClient] Cache miss for product %d, fetching from API", productID)
	product, err := cpc.client.GetProductByID(ctx, productID)
	if err != nil {
		log.Errorf("[CachedProductClient] Failed to get product %d from API: %v", productID, err)
		return nil, err
	}

	// Simpan ke cache
	err = cpc.redis.Set(ctx, cacheKey, product, cpc.ttl)
	if err != nil {
		log.Warnf("[CachedProductClient] Failed to cache product %d: %v", productID, err)
		// Don't return error, just log warning
	} else {
		log.Infof("[CachedProductClient] Successfully cached product %d", productID)
	}

	return product, nil
}

// GetProductByBarcode mengambil product berdasarkan barcode dari cache atau API
func (cpc *CachedProductClient) GetProductByBarcode(ctx context.Context, barcode string) (*ProductResponse, error) {
	cacheKey := fmt.Sprintf("product:barcode:%s", barcode)

	// Coba ambil dari cache dulu
	var cachedProduct ProductResponse
	err := cpc.redis.Get(ctx, cacheKey, &cachedProduct)
	if err == nil {
		log.Infof("[CachedProductClient] Cache hit for barcode %s", barcode)
		return &cachedProduct, nil
	}

	// Cache miss, ambil dari API
	log.Infof("[CachedProductClient] Cache miss for barcode %s, fetching from API", barcode)
	product, err := cpc.client.GetProductByBarcode(ctx, barcode)
	if err != nil {
		log.Errorf("[CachedProductClient] Failed to get product with barcode %s from API: %v", barcode, err)
		return nil, err
	}

	// Simpan ke cache
	err = cpc.redis.Set(ctx, cacheKey, product, cpc.ttl)
	if err != nil {
		log.Warnf("[CachedProductClient] Failed to cache product with barcode %s: %v", barcode, err)
		// Don't return error, just log warning
	} else {
		log.Infof("[CachedProductClient] Successfully cached product with barcode %s", barcode)
	}

	return product, nil
}

// GetProductsByIDs mengambil multiple products dari cache atau API
func (cpc *CachedProductClient) GetProductsByIDs(ctx context.Context, productIDs []uint) ([]ProductResponse, error) {
	if len(productIDs) == 0 {
		return []ProductResponse{}, nil
	}

	// Jika hanya satu product, gunakan single product method
	if len(productIDs) == 1 {
		product, err := cpc.GetProductByID(ctx, productIDs[0])
		if err != nil {
			return nil, err
		}
		return []ProductResponse{*product}, nil
	}

	cacheKey := cpc.generateCacheKeyMultiple("multiple", productIDs)

	// Coba ambil dari cache dulu
	var cachedProducts []ProductResponse
	err := cpc.redis.Get(ctx, cacheKey, &cachedProducts)
	if err == nil {
		log.Infof("[CachedProductClient] Cache hit for %d products", len(cachedProducts))
		return cachedProducts, nil
	}

	// Cache miss, ambil dari API
	log.Infof("[CachedProductClient] Cache miss for %d products, fetching from API", len(productIDs))
	products, err := cpc.client.GetProductsByIDs(ctx, productIDs)
	if err != nil {
		log.Errorf("[CachedProductClient] Failed to get products from API: %v", err)
		return nil, err
	}

	// Simpan ke cache
	err = cpc.redis.Set(ctx, cacheKey, products, cpc.ttl)
	if err != nil {
		log.Warnf("[CachedProductClient] Failed to cache products: %v", err)
		// Don't return error, just log warning
	} else {
		log.Infof("[CachedProductClient] Successfully cached %d products", len(products))
	}

	return products, nil
}

// GetProducts mengambil list products dengan pagination (tidak di-cache karena dynamic)
func (cpc *CachedProductClient) GetProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]ProductResponse, error) {
	// Untuk pagination, kita tidak cache karena parameter bisa berubah
	// Tapi kita bisa cache individual products yang diambil
	log.Infof("[CachedProductClient] Getting products with pagination (not cached)")
	return cpc.client.GetProducts(ctx, page, limit, search, sortBy, sortOrder)
}

// HealthCheck melakukan health check ke API Gateway
func (cpc *CachedProductClient) HealthCheck(ctx context.Context) error {
	return cpc.client.HealthCheck(ctx)
}

// InvalidateCache menghapus cache untuk product tertentu
func (cpc *CachedProductClient) InvalidateCache(ctx context.Context, productID uint) error {
	cacheKey := cpc.generateCacheKey("single", productID)
	err := cpc.redis.Delete(ctx, cacheKey)
	if err != nil {
		log.Errorf("[CachedProductClient] Failed to invalidate cache for product %d: %v", productID, err)
		return err
	}
	log.Infof("[CachedProductClient] Successfully invalidated cache for product %d", productID)
	return nil
}

// InvalidateMultipleCache menghapus cache untuk multiple products
func (cpc *CachedProductClient) InvalidateMultipleCache(ctx context.Context, productIDs []uint) error {
	cacheKey := cpc.generateCacheKeyMultiple("multiple", productIDs)
	err := cpc.redis.Delete(ctx, cacheKey)
	if err != nil {
		log.Errorf("[CachedProductClient] Failed to invalidate cache for products: %v", err)
		return err
	}
	log.Infof("[CachedProductClient] Successfully invalidated cache for %d products", len(productIDs))
	return nil
}

// GetCacheStats mendapatkan statistik cache
func (cpc *CachedProductClient) GetCacheStats(ctx context.Context) (map[string]interface{}, error) {
	// Implementasi untuk mendapatkan statistik cache
	// Bisa berupa hit rate, miss rate, dll
	stats := map[string]interface{}{
		"cache_ttl":       cpc.ttl.String(),
		"redis_connected": true,
	}
	return stats, nil
}

// WarmUpCache melakukan pre-loading cache untuk products yang sering diakses
func (cpc *CachedProductClient) WarmUpCache(ctx context.Context, productIDs []uint) error {
	log.Infof("[CachedProductClient] Warming up cache for %d products", len(productIDs))

	for _, productID := range productIDs {
		// Cek apakah sudah ada di cache
		cacheKey := cpc.generateCacheKey("single", productID)
		exists, err := cpc.redis.Exists(ctx, cacheKey)
		if err != nil {
			log.Warnf("[CachedProductClient] Failed to check cache existence for product %d: %v", productID, err)
			continue
		}

		if !exists {
			// Load ke cache
			_, err := cpc.GetProductByID(ctx, productID)
			if err != nil {
				log.Warnf("[CachedProductClient] Failed to warm up cache for product %d: %v", productID, err)
			}
		}
	}

	log.Infof("[CachedProductClient] Cache warm-up completed")
	return nil
}
