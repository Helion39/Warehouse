package jwt

import (
	"testing"
	"time"
)

func TestGenerateInternalToken(t *testing.T) {
	config := JWTConfig{
		SecretKey: "test-secret-key",
		Issuer:    "test-issuer",
		Duration:  1 * time.Hour,
	}

	token, err := GenerateInternalToken(config)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if token == "" {
		t.Fatal("Expected non-empty token")
	}

	// Token harus memiliki 3 parts (header.payload.signature)
	parts := splitToken(token)
	if len(parts) != 3 {
		t.Errorf("Expected 3 parts, got %d", len(parts))
	}
}

func TestValidateToken(t *testing.T) {
	config := JWTConfig{
		SecretKey: "test-secret-key",
		Issuer:    "test-issuer",
		Duration:  1 * time.Hour,
	}

	// Generate token
	token, err := GenerateInternalToken(config)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate token
	claims, err := ValidateToken(token, config.SecretKey)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Check claims
	if claims.UserID != 0 {
		t.Errorf("Expected UserID 0, got %d", claims.UserID)
	}

	if claims.Email != "system@warehouse.internal" {
		t.Errorf("Expected Email 'system@warehouse.internal', got %s", claims.Email)
	}

	if claims.Roles != "system" {
		t.Errorf("Expected Roles 'system', got %s", claims.Roles)
	}

	if claims.Issuer != config.Issuer {
		t.Errorf("Expected Issuer '%s', got %s", config.Issuer, claims.Issuer)
	}

	if claims.Subject != "internal-service-communication" {
		t.Errorf("Expected Subject 'internal-service-communication', got %s", claims.Subject)
	}
}

func TestValidateToken_InvalidSecret(t *testing.T) {
	config := JWTConfig{
		SecretKey: "test-secret-key",
		Issuer:    "test-issuer",
		Duration:  1 * time.Hour,
	}

	// Generate token
	token, err := GenerateInternalToken(config)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate with wrong secret
	_, err = ValidateToken(token, "wrong-secret-key")
	if err == nil {
		t.Fatal("Expected error for invalid secret")
	}
}

func TestValidateToken_ExpiredToken(t *testing.T) {
	config := JWTConfig{
		SecretKey: "test-secret-key",
		Issuer:    "test-issuer",
		Duration:  -1 * time.Hour, // Expired token
	}

	// Generate expired token
	token, err := GenerateInternalToken(config)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate expired token
	_, err = ValidateToken(token, config.SecretKey)
	if err == nil {
		t.Fatal("Expected error for expired token")
	}
}

func TestValidateToken_InvalidFormat(t *testing.T) {
	// Test with invalid token format
	_, err := ValidateToken("invalid-token-format", "test-secret")
	if err == nil {
		t.Fatal("Expected error for invalid token format")
	}
}

func TestTokenExpiration(t *testing.T) {
	config := JWTConfig{
		SecretKey: "test-secret-key",
		Issuer:    "test-issuer",
		Duration:  100 * time.Millisecond, // Very short duration
	}

	// Generate token
	token, err := GenerateInternalToken(config)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate immediately (should work)
	_, err = ValidateToken(token, config.SecretKey)
	if err != nil {
		t.Fatalf("Expected no error for valid token, got %v", err)
	}

	// Wait for token to expire
	time.Sleep(150 * time.Millisecond)

	// Validate expired token (should fail)
	_, err = ValidateToken(token, config.SecretKey)
	if err == nil {
		t.Fatal("Expected error for expired token")
	}
}

// Helper function untuk split token
func splitToken(token string) []string {
	// This is a simplified version, in real implementation you'd use strings.Split
	// For testing purposes, we'll just count the dots
	count := 0
	for _, char := range token {
		if char == '.' {
			count++
		}
	}
	return make([]string, count+1)
}
