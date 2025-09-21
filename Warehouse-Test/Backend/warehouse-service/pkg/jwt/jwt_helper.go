package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// JWTClaims menyimpan data yang akan di-encode dalam JWT token
type JWTClaims struct {
	UserID    uint   `json:"user_id"`
	Email     string `json:"email"`
	Roles     string `json:"roles"`
	ExpiresAt int64  `json:"exp"`
	IssuedAt  int64  `json:"iat"`
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
}

// JWTConfig menyimpan konfigurasi JWT
type JWTConfig struct {
	SecretKey string
	Issuer    string
	Duration  time.Duration
}

// GenerateInternalToken menghasilkan JWT token untuk komunikasi internal antar service
func GenerateInternalToken(config JWTConfig) (string, error) {
	now := time.Now()
	expiresAt := now.Add(config.Duration)

	claims := &JWTClaims{
		UserID:    0, // System user ID untuk internal communication
		Email:     "system@warehouse.internal",
		Roles:     "system",
		ExpiresAt: expiresAt.Unix(),
		IssuedAt:  now.Unix(),
		Issuer:    config.Issuer,
		Subject:   "internal-service-communication",
	}

	// Create JWT token (simplified version)
	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}

	// Encode header
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("failed to marshal header: %w", err)
	}
	headerEncoded := base64.RawURLEncoding.EncodeToString(headerJSON)

	// Encode payload
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payload: %w", err)
	}
	payloadEncoded := base64.RawURLEncoding.EncodeToString(payloadJSON)

	// Create signature
	signatureInput := headerEncoded + "." + payloadEncoded
	h := hmac.New(sha256.New, []byte(config.SecretKey))
	h.Write([]byte(signatureInput))
	signature := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	// Combine all parts
	token := signatureInput + "." + signature

	return token, nil
}

// ValidateToken memvalidasi JWT token dan mengembalikan claims
func ValidateToken(tokenString, secretKey string) (*JWTClaims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	headerEncoded := parts[0]
	payloadEncoded := parts[1]
	signatureEncoded := parts[2]

	// Verify signature
	signatureInput := headerEncoded + "." + payloadEncoded
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(signatureInput))
	expectedSignature := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	if signatureEncoded != expectedSignature {
		return nil, fmt.Errorf("invalid signature")
	}

	// Decode payload
	payloadJSON, err := base64.RawURLEncoding.DecodeString(payloadEncoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode payload: %w", err)
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal claims: %w", err)
	}

	// Check expiration
	if time.Now().Unix() > claims.ExpiresAt {
		return nil, fmt.Errorf("token expired")
	}

	return &claims, nil
}
