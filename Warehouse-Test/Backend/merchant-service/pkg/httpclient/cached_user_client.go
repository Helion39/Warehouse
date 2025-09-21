package httpclient

import (
	"context"
	"fmt"
	"time"

	"warehouse-project-go/merchant-service/pkg/redis"

	"github.com/gofiber/fiber/v2/log"
)

// CachedUserClient adalah wrapper untuk UserClient dengan Redis caching
type CachedUserClient struct {
	client *UserClient
	redis  *redis.RedisClient
	ttl    time.Duration
}

// NewCachedUserClient membuat instance baru dari CachedUserClient
func NewCachedUserClient(apiGatewayURL, jwtSecretKey, jwtIssuer string, redisClient *redis.RedisClient) *CachedUserClient {
	return &CachedUserClient{
		client: NewUserClient(apiGatewayURL, jwtSecretKey, jwtIssuer),
		redis:  redisClient,
		ttl:    30 * time.Minute, // Cache untuk 30 menit
	}
}

// generateCacheKey menghasilkan key untuk Redis cache
func (cuc *CachedUserClient) generateCacheKey(prefix string, id uint) string {
	return fmt.Sprintf("user:%s:%d", prefix, id)
}

// generateCacheKeyMultiple menghasilkan key untuk multiple users
func (cuc *CachedUserClient) generateCacheKeyMultiple(prefix string, ids []uint) string {
	key := fmt.Sprintf("users:%s:", prefix)
	for _, id := range ids {
		key += fmt.Sprintf("%d,", id)
	}
	return key[:len(key)-1] // Remove trailing comma
}

// GetUserByID mengambil user dari cache atau API
func (cuc *CachedUserClient) GetUserByID(ctx context.Context, userID uint) (*UserResponse, error) {
	cacheKey := cuc.generateCacheKey("single", userID)

	// Step 1: Coba ambil dari Redis cache dulu
	log.Infof("[CachedUserClient] Checking cache for user %d with key: %s", userID, cacheKey)
	var cachedUser UserResponse
	err := cuc.redis.Get(ctx, cacheKey, &cachedUser)
	if err == nil {
		// Cache hit - data ditemukan di Redis
		log.Infof("[CachedUserClient] ✅ Cache HIT for user %d: %s", userID, cachedUser.Name)
		return &cachedUser, nil
	}

	// Cache miss - data tidak ada di Redis
	log.Infof("[CachedUserClient] ❌ Cache MISS for user %d, fetching from user-service", userID)

	// Step 2: Ambil data dari user-service
	user, err := cuc.client.GetUserByID(ctx, userID)
	if err != nil {
		log.Errorf("[CachedUserClient] Failed to get user %d from user-service: %v", userID, err)
		return nil, err
	}

	// Step 3: Simpan data ke Redis cache untuk next request
	log.Infof("[CachedUserClient] Storing user %d to cache with TTL: %v", userID, cuc.ttl)
	err = cuc.redis.Set(ctx, cacheKey, user, cuc.ttl)
	if err != nil {
		log.Warnf("[CachedUserClient] ⚠️ Failed to cache user %d: %v (will continue without caching)", userID, err)
		// Don't return error, just log warning - service tetap berfungsi
	} else {
		log.Infof("[CachedUserClient] ✅ Successfully cached user %d: %s", userID, user.Name)
	}

	return user, nil
}

// GetUsersByIDsOptimized mengambil multiple users dengan optimasi partial cache hit
func (cuc *CachedUserClient) GetUsersByIDsOptimized(ctx context.Context, userIDs []uint) ([]UserResponse, error) {
	if len(userIDs) == 0 {
		log.Infof("[CachedUserClient] No user IDs provided, returning empty result")
		return []UserResponse{}, nil
	}

	// Jika hanya satu user, gunakan single user method
	if len(userIDs) == 1 {
		log.Infof("[CachedUserClient] Single user request, using GetUserByID method")
		user, err := cuc.GetUserByID(ctx, userIDs[0])
		if err != nil {
			return nil, err
		}
		return []UserResponse{*user}, nil
	}

	log.Infof("[CachedUserClient] Optimized batch request for %d users", len(userIDs))

	// Step 1: Cek cache untuk setiap user individual
	var cachedUsers []UserResponse
	var missingUserIDs []uint
	userMap := make(map[uint]*UserResponse)

	for _, userID := range userIDs {
		cacheKey := cuc.generateCacheKey("single", userID)
		var cachedUser UserResponse

		err := cuc.redis.Get(ctx, cacheKey, &cachedUser)
		if err == nil {
			// Cache hit untuk user ini
			log.Infof("[CachedUserClient] ✅ Individual cache HIT for user %d: %s", userID, cachedUser.Name)
			userMap[userID] = &cachedUser
			cachedUsers = append(cachedUsers, cachedUser)
		} else {
			// Cache miss untuk user ini
			log.Infof("[CachedUserClient] ❌ Individual cache MISS for user %d", userID)
			missingUserIDs = append(missingUserIDs, userID)
		}
	}

	// Step 2: Jika ada user yang tidak ada di cache, ambil dari user-service
	if len(missingUserIDs) > 0 {
		log.Infof("[CachedUserClient] Fetching %d missing users from user-service", len(missingUserIDs))

		// Ambil data yang tidak ada di cache
		fetchedUsers, err := cuc.client.GetUsersByIDs(ctx, missingUserIDs)
		if err != nil {
			log.Errorf("[CachedUserClient] Failed to get missing users from user-service: %v", err)
			return nil, err
		}

		// Simpan ke cache individual dan tambahkan ke result
		for _, user := range fetchedUsers {
			cacheKey := cuc.generateCacheKey("single", user.ID)
			err := cuc.redis.Set(ctx, cacheKey, user, cuc.ttl)
			if err != nil {
				log.Warnf("[CachedUserClient] ⚠️ Failed to cache user %d: %v", user.ID, err)
			} else {
				log.Infof("[CachedUserClient] ✅ Cached individual user %d: %s", user.ID, user.Name)
			}

			userMap[user.ID] = &user
			cachedUsers = append(cachedUsers, user)
		}
	}

	// Step 3: Return users dalam urutan yang sama dengan input
	var result []UserResponse
	for _, userID := range userIDs {
		if user, exists := userMap[userID]; exists {
			result = append(result, *user)
		}
	}

	log.Infof("[CachedUserClient] ✅ Optimized batch completed: %d from cache, %d from API",
		len(cachedUsers)-len(missingUserIDs), len(missingUserIDs))

	return result, nil
}

// GetUsersByIDs mengambil multiple users dari cache atau API
func (cuc *CachedUserClient) GetUsersByIDs(ctx context.Context, userIDs []uint) ([]UserResponse, error) {
	// Gunakan optimized version untuk performa yang lebih baik
	return cuc.GetUsersByIDsOptimized(ctx, userIDs)
}

// HealthCheck melakukan health check ke API Gateway
func (cuc *CachedUserClient) HealthCheck(ctx context.Context) error {
	return cuc.client.HealthCheck(ctx)
}
