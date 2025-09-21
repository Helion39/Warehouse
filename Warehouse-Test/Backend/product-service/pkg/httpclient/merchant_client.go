package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"warehouse-project-go/product-service/pkg/jwt"

	"github.com/gofiber/fiber/v2/log"
)

type MerchantClient struct {
	apiGatewayURL string
	jwtSecretKey  string
	jwtIssuer     string
	httpClient    *http.Client
}

type MerchantProductStockResponse struct {
	ProductID  uint `json:"product_id"`
	TotalStock int  `json:"total_stock"`
}

type MerchantProductStockServiceResponse struct {
	Message string                       `json:"message"`
	Data    MerchantProductStockResponse `json:"data"`
	Error   string                       `json:"error,omitempty"`
}

func NewMerchantClient(apiGatewayURL, jwtSecretKey, jwtIssuer string) *MerchantClient {
	return &MerchantClient{
		apiGatewayURL: apiGatewayURL,
		jwtSecretKey:  jwtSecretKey,
		jwtIssuer:     jwtIssuer,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// generateInternalToken menghasilkan JWT token untuk komunikasi internal
func (mc *MerchantClient) generateInternalToken() (string, error) {
	config := jwt.JWTConfig{
		SecretKey: mc.jwtSecretKey,
		Issuer:    mc.jwtIssuer,
		Duration:  1 * time.Hour, // Token valid untuk 1 jam
	}

	return jwt.GenerateInternalToken(config)
}

// GetProductStockAcrossMerchants mengambil total stock product di semua merchant
func (mc *MerchantClient) GetProductStockAcrossMerchants(ctx context.Context, productID uint) (int, error) {
	url := fmt.Sprintf("%s/api/v1/merchant-products/%d/total-stock", mc.apiGatewayURL, productID)

	log.Infof("[MerchantClient] Getting total stock for product %d from API Gateway: %s", productID, url)

	// Generate internal token
	token, err := mc.generateInternalToken()
	if err != nil {
		log.Errorf("[MerchantClient] Failed to generate token for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] Failed to create request for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := mc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[MerchantClient] Failed to send request for product %d: %v (duration: %v)", productID, err, duration)
		return 0, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[MerchantClient] Product %d request completed in %v with status %d", productID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[MerchantClient] Failed to read response body for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] Product %d request failed with status %d: %s", productID, resp.StatusCode, string(body))
		return 0, fmt.Errorf("merchant service returned status %d: %s", resp.StatusCode, string(body))
	}

	var stockResp MerchantProductStockServiceResponse
	if err := json.Unmarshal(body, &stockResp); err != nil {
		log.Errorf("[MerchantClient] Failed to unmarshal response for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[MerchantClient] Successfully retrieved total stock for product %d: %d", productID, stockResp.Data.TotalStock)
	return stockResp.Data.TotalStock, nil
}

// DeleteAllProductMerchantProducts menghapus semua merchant products yang terkait dengan product tertentu
func (mc *MerchantClient) DeleteAllProductMerchantProducts(ctx context.Context, productID uint) error {
	url := fmt.Sprintf("%s/api/v1/merchant-products/product/%d", mc.apiGatewayURL, productID)

	log.Infof("[MerchantClient] Deleting all merchant products for product %d from API Gateway: %s", productID, url)

	// Generate internal token
	token, err := mc.generateInternalToken()
	if err != nil {
		log.Errorf("[MerchantClient] Failed to generate token for product %d: %v", productID, err)
		return fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] Failed to create request for product %d: %v", productID, err)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := mc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[MerchantClient] Failed to send request for product %d: %v (duration: %v)", productID, err, duration)
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[MerchantClient] Product %d delete request completed in %v with status %d", productID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[MerchantClient] Failed to read response body for product %d: %v", productID, err)
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] Product %d delete request failed with status %d: %s", productID, resp.StatusCode, string(body))
		return fmt.Errorf("merchant service returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Infof("[MerchantClient] Successfully deleted all merchant products for product %d", productID)
	return nil
}
