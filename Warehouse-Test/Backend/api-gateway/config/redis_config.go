package config

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisConfig konfigurasi untuk Redis
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
	PoolSize int
}

// LoadRedisConfig memuat konfigurasi Redis dari environment variables
func LoadRedisConfig() RedisConfig {
	db, _ := strconv.Atoi(getRedisEnv("REDIS_DB", "0"))
	poolSize, _ := strconv.Atoi(getRedisEnv("REDIS_POOL_SIZE", "10"))

	return RedisConfig{
		Host:     getRedisEnv("REDIS_HOST", "localhost"),
		Port:     getRedisEnv("REDIS_PORT", "6379"),
		Password: getRedisEnv("REDIS_PASSWORD", ""),
		DB:       db,
		PoolSize: poolSize,
	}
}

// NewRedisClient membuat Redis client baru
func NewRedisClient(config RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     config.Host + ":" + config.Port,
		Password: config.Password,
		DB:       config.DB,
		PoolSize: config.PoolSize,
	})
}

// TestRedisConnection menguji koneksi ke Redis
func TestRedisConnection(client *redis.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	return err
}

// getRedisEnv helper function untuk environment variables
func getRedisEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
