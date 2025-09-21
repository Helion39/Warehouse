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

type WarehouseClient struct {
	apiGatewayURL string
	jwtSecretKey  string
	jwtIssuer     string
	httpClient    *http.Client
}

type ProductStockResponse struct {
	ProductID  uint `json:"product_id"`
	TotalStock int  `json:"total_stock"`
}

type ProductStockServiceResponse struct {
	Message string               `json:"message"`
	Data    ProductStockResponse `json:"data"`
	Error   string               `json:"error,omitempty"`
}

func NewWarehouseClient(apiGatewayURL, jwtSecretKey, jwtIssuer string) *WarehouseClient {
	return &WarehouseClient{
		apiGatewayURL: apiGatewayURL,
		jwtSecretKey:  jwtSecretKey,
		jwtIssuer:     jwtIssuer,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// generateInternalToken menghasilkan JWT token untuk komunikasi internal
func (wc *WarehouseClient) generateInternalToken() (string, error) {
	config := jwt.JWTConfig{
		SecretKey: wc.jwtSecretKey,
		Issuer:    wc.jwtIssuer,
		Duration:  1 * time.Hour, // Token valid untuk 1 jam
	}

	return jwt.GenerateInternalToken(config)
}

// GetProductStockAcrossWarehouses mengambil total stock product di semua warehouse
func (wc *WarehouseClient) GetProductStockAcrossWarehouses(ctx context.Context, productID uint) (int, error) {
	url := fmt.Sprintf("%s/api/v1/warehouses/products/%d/total-stock", wc.apiGatewayURL, productID)

	log.Infof("[WarehouseClient] Getting total stock for product %d from API Gateway: %s", productID, url)

	// Generate internal token
	token, err := wc.generateInternalToken()
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to generate token for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to create request for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := wc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[WarehouseClient] Failed to send request for product %d: %v (duration: %v)", productID, err, duration)
		return 0, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[WarehouseClient] Product %d request completed in %v with status %d", productID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to read response body for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[WarehouseClient] Product %d request failed with status %d: %s", productID, resp.StatusCode, string(body))
		return 0, fmt.Errorf("warehouse service returned status %d: %s", resp.StatusCode, string(body))
	}

	var stockResp ProductStockServiceResponse
	if err := json.Unmarshal(body, &stockResp); err != nil {
		log.Errorf("[WarehouseClient] Failed to unmarshal response for product %d: %v", productID, err)
		return 0, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[WarehouseClient] Successfully retrieved total stock for product %d: %d", productID, stockResp.Data.TotalStock)
	return stockResp.Data.TotalStock, nil
}

// DeleteAllProductWarehouseProducts menghapus semua warehouse products yang terkait dengan product tertentu
func (wc *WarehouseClient) DeleteAllProductWarehouseProducts(ctx context.Context, productID uint) error {
	url := fmt.Sprintf("%s/api/v1/warehouses/products/product/%d", wc.apiGatewayURL, productID)

	log.Infof("[WarehouseClient] Deleting all warehouse products for product %d from API Gateway: %s", productID, url)

	// Generate internal token
	token, err := wc.generateInternalToken()
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to generate token for product %d: %v", productID, err)
		return fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to create request for product %d: %v", productID, err)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := wc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[WarehouseClient] Failed to send request for product %d: %v (duration: %v)", productID, err, duration)
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[WarehouseClient] Product %d delete request completed in %v with status %d", productID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to read response body for product %d: %v", productID, err)
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[WarehouseClient] Product %d delete request failed with status %d: %s", productID, resp.StatusCode, string(body))
		return fmt.Errorf("warehouse service returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Infof("[WarehouseClient] Successfully deleted all warehouse products for product %d", productID)
	return nil
}
