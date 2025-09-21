package middleware

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// RedisRateLimiterConfig konfigurasi untuk Redis rate limiter
type RedisRateLimiterConfig struct {
	Max         int
	Expiration  time.Duration
	KeyPrefix   string
	RedisClient *redis.Client
}

// RedisRateLimiter middleware untuk rate limiting dengan Redis
func RedisRateLimiter(config RedisRateLimiterConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		// Generate key berdasarkan IP
		key := fmt.Sprintf("%s:%s", config.KeyPrefix, c.IP())

		// Cek apakah key sudah ada
		current, err := config.RedisClient.Get(ctx, key).Result()
		if err != nil && err != redis.Nil {
			// Error selain key tidak ditemukan
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to get rate limit",
			})
		}

		if err == redis.Nil {
			// Key tidak ada, buat baru
			err = config.RedisClient.Set(ctx, key, "1", config.Expiration).Err()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{
					"error":   "Internal Server Error",
					"message": "Failed to set rate limit",
				})
			}
			return c.Next()
		}

		// Parse current count
		count, err := strconv.Atoi(current)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to parse rate limit count",
			})
		}

		// Cek apakah sudah melebihi limit
		if count >= config.Max {
			return c.Status(429).JSON(fiber.Map{
				"error":       "Too Many Requests",
				"message":     "Rate limit exceeded. Please try again later.",
				"retry_after": config.Expiration.Seconds(),
				"limit":       config.Max,
				"current":     count,
			})
		}

		// Increment counter
		err = config.RedisClient.Incr(ctx, key).Err()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to increment rate limit",
			})
		}

		// Set expiration jika ini adalah increment pertama
		if count == 0 {
			err = config.RedisClient.Expire(ctx, key, config.Expiration).Err()
			if err != nil {
				// Log error tapi jangan return error
				fmt.Printf("Failed to set expiration for key %s: %v\n", key, err)
			}
		}

		// Add headers untuk monitoring
		c.Set("X-RateLimit-Limit", strconv.Itoa(config.Max))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(config.Max-count-1))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Expiration).Unix(), 10))

		return c.Next()
	}
}

// RedisGlobalRateLimiter middleware untuk global rate limiting dengan Redis
func RedisGlobalRateLimiter(config RedisRateLimiterConfig) fiber.Handler {
	config.KeyPrefix = "global"
	return RedisRateLimiter(config)
}

// RedisAuthRateLimiter middleware untuk auth rate limiting dengan Redis
func RedisAuthRateLimiter(config RedisRateLimiterConfig) fiber.Handler {
	config.KeyPrefix = "auth"
	return RedisRateLimiter(config)
}

// RedisAPIRateLimiter middleware untuk API rate limiting dengan Redis
func RedisAPIRateLimiter(config RedisRateLimiterConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()

		// Generate key berdasarkan IP + user ID (jika ada)
		userID := c.Locals("user_id")
		var key string
		if userID != nil {
			key = fmt.Sprintf("api:%s:%d", c.IP(), userID.(uint))
		} else {
			key = fmt.Sprintf("api:%s", c.IP())
		}

		// Cek apakah key sudah ada
		current, err := config.RedisClient.Get(ctx, key).Result()
		if err != nil && err != redis.Nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to get rate limit",
			})
		}

		if err == redis.Nil {
			// Key tidak ada, buat baru
			err = config.RedisClient.Set(ctx, key, "1", config.Expiration).Err()
			if err != nil {
				return c.Status(500).JSON(fiber.Map{
					"error":   "Internal Server Error",
					"message": "Failed to set rate limit",
				})
			}
			return c.Next()
		}

		// Parse current count
		count, err := strconv.Atoi(current)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to parse rate limit count",
			})
		}

		// Cek apakah sudah melebihi limit
		if count >= config.Max {
			return c.Status(429).JSON(fiber.Map{
				"error":       "Too Many Requests",
				"message":     "API rate limit exceeded. Please try again later.",
				"retry_after": config.Expiration.Seconds(),
				"limit":       config.Max,
				"current":     count,
			})
		}

		// Increment counter
		err = config.RedisClient.Incr(ctx, key).Err()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "Internal Server Error",
				"message": "Failed to increment rate limit",
			})
		}

		// Set expiration jika ini adalah increment pertama
		if count == 0 {
			err = config.RedisClient.Expire(ctx, key, config.Expiration).Err()
			if err != nil {
				fmt.Printf("Failed to set expiration for key %s: %v\n", key, err)
			}
		}

		// Add headers untuk monitoring
		c.Set("X-RateLimit-Limit", strconv.Itoa(config.Max))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(config.Max-count-1))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Expiration).Unix(), 10))

		return c.Next()
	}
}
