package redis

import (
	"context"
	"testing"
	"time"
)

func TestNewRedisClient(t *testing.T) {
	client := NewRedisClient("localhost", "6379")
	if client == nil {
		t.Fatal("Expected non-nil Redis client")
	}
}

func TestRedisSetAndGet(t *testing.T) {
	client := NewRedisClient("localhost", "6379")
	ctx := context.Background()

	// Test data
	testData := map[string]interface{}{
		"id":    1,
		"name":  "Test Product",
		"price": 10000,
	}

	key := "test:product:1"
	expiration := 1 * time.Hour

	// Set data
	err := client.Set(ctx, key, testData, expiration)
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}

	// Get data
	var retrievedData map[string]interface{}
	err = client.Get(ctx, key, &retrievedData)
	if err != nil {
		t.Fatalf("Failed to get data: %v", err)
	}

	// Verify data
	if retrievedData["id"].(float64) != float64(testData["id"].(int)) {
		t.Errorf("Expected id %v, got %v", testData["id"], retrievedData["id"])
	}

	if retrievedData["name"] != testData["name"] {
		t.Errorf("Expected name %v, got %v", testData["name"], retrievedData["name"])
	}

	if retrievedData["price"].(float64) != float64(testData["price"].(int)) {
		t.Errorf("Expected price %v, got %v", testData["price"], retrievedData["price"])
	}
}

func TestRedisExists(t *testing.T) {
	client := NewRedisClient("localhost", "6379")
	ctx := context.Background()

	key := "test:exists:1"
	testData := "test value"

	// Set data
	err := client.Set(ctx, key, testData, 1*time.Hour)
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}

	// Check if exists
	exists, err := client.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Failed to check existence: %v", err)
	}

	if !exists {
		t.Error("Expected key to exist")
	}

	// Check non-existent key
	exists, err = client.Exists(ctx, "non:existent:key")
	if err != nil {
		t.Fatalf("Failed to check non-existent key: %v", err)
	}

	if exists {
		t.Error("Expected key to not exist")
	}
}

func TestRedisTTL(t *testing.T) {
	client := NewRedisClient("localhost", "6379")
	ctx := context.Background()

	key := "test:ttl:1"
	testData := "test value"
	expiration := 1 * time.Hour

	// Set data with expiration
	err := client.Set(ctx, key, testData, expiration)
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}

	// Get TTL
	ttl, err := client.TTL(ctx, key)
	if err != nil {
		t.Fatalf("Failed to get TTL: %v", err)
	}

	// TTL should be close to expiration time
	if ttl < 0 || ttl > expiration {
		t.Errorf("Expected TTL to be between 0 and %v, got %v", expiration, ttl)
	}
}

func TestRedisDelete(t *testing.T) {
	client := NewRedisClient("localhost", "6379")
	ctx := context.Background()

	key := "test:delete:1"
	testData := "test value"

	// Set data
	err := client.Set(ctx, key, testData, 1*time.Hour)
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
	}

	// Verify it exists
	exists, err := client.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Failed to check existence: %v", err)
	}

	if !exists {
		t.Error("Expected key to exist before deletion")
	}

	// Delete data
	err = client.Delete(ctx, key)
	if err != nil {
		t.Fatalf("Failed to delete key: %v", err)
	}

	// Verify it doesn't exist
	exists, err = client.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Failed to check existence after deletion: %v", err)
	}

	if exists {
		t.Error("Expected key to not exist after deletion")
	}
}

func TestRedisGetNonExistent(t *testing.T) {
	client := NewRedisClient("localhost", "6379")
	ctx := context.Background()

	key := "non:existent:key"
	var data interface{}

	err := client.Get(ctx, key, &data)
	if err == nil {
		t.Error("Expected error for non-existent key")
	}

	expectedError := "key not found: non:existent:key"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}
