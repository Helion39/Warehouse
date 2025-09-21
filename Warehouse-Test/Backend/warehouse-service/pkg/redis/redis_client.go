package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

// NewRedisClient membuat instance baru dari Redis client
func NewRedisClient(host, port string) *RedisClient {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: "", // no password set
		DB:       0,  // use default DB
		PoolSize: 10, // connection pool size
	})

	return &RedisClient{
		client: client,
	}
}

// Ping melakukan health check ke Redis
func (rc *RedisClient) Ping(ctx context.Context) error {
	_, err := rc.client.Ping(ctx).Result()
	if err != nil {
		log.Errorf("[RedisClient] Ping failed: %v", err)
		return fmt.Errorf("redis ping failed: %w", err)
	}
	log.Infof("[RedisClient] Redis connection successful")
	return nil
}

// Set menyimpan data ke Redis dengan expiration
func (rc *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	// Serialize value ke JSON
	jsonData, err := json.Marshal(value)
	if err != nil {
		log.Errorf("[RedisClient] Failed to marshal value for key %s: %v", key, err)
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	// Set ke Redis dengan expiration
	err = rc.client.Set(ctx, key, jsonData, expiration).Err()
	if err != nil {
		log.Errorf("[RedisClient] Failed to set key %s: %v", key, err)
		return fmt.Errorf("failed to set key: %w", err)
	}

	log.Infof("[RedisClient] Successfully cached key: %s (expires in %v)", key, expiration)
	return nil
}

// Get mengambil data dari Redis
func (rc *RedisClient) Get(ctx context.Context, key string, dest interface{}) error {
	// Get dari Redis
	jsonData, err := rc.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			log.Infof("[RedisClient] Cache miss for key: %s", key)
			return fmt.Errorf("key not found: %s", key)
		}
		log.Errorf("[RedisClient] Failed to get key %s: %v", key, err)
		return fmt.Errorf("failed to get key: %w", err)
	}

	// Deserialize JSON ke struct
	err = json.Unmarshal([]byte(jsonData), dest)
	if err != nil {
		log.Errorf("[RedisClient] Failed to unmarshal value for key %s: %v", key, err)
		return fmt.Errorf("failed to unmarshal value: %w", err)
	}

	log.Infof("[RedisClient] Cache hit for key: %s", key)
	return nil
}

// Delete menghapus data dari Redis
func (rc *RedisClient) Delete(ctx context.Context, key string) error {
	err := rc.client.Del(ctx, key).Err()
	if err != nil {
		log.Errorf("[RedisClient] Failed to delete key %s: %v", key, err)
		return fmt.Errorf("failed to delete key: %w", err)
	}

	log.Infof("[RedisClient] Successfully deleted key: %s", key)
	return nil
}

// Exists mengecek apakah key ada di Redis
func (rc *RedisClient) Exists(ctx context.Context, key string) (bool, error) {
	result, err := rc.client.Exists(ctx, key).Result()
	if err != nil {
		log.Errorf("[RedisClient] Failed to check existence of key %s: %v", key, err)
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}

	return result > 0, nil
}

// TTL mendapatkan time to live dari key
func (rc *RedisClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := rc.client.TTL(ctx, key).Result()
	if err != nil {
		log.Errorf("[RedisClient] Failed to get TTL for key %s: %v", key, err)
		return 0, fmt.Errorf("failed to get TTL: %w", err)
	}

	return ttl, nil
}

// Close menutup koneksi Redis
func (rc *RedisClient) Close() error {
	return rc.client.Close()
}

// FlushAll menghapus semua data di Redis (untuk testing)
func (rc *RedisClient) FlushAll(ctx context.Context) error {
	err := rc.client.FlushAll(ctx).Err()
	if err != nil {
		log.Errorf("[RedisClient] Failed to flush all: %v", err)
		return fmt.Errorf("failed to flush all: %w", err)
	}

	log.Infof("[RedisClient] Successfully flushed all data")
	return nil
}
