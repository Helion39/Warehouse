package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"warehouse-project-go/merchant-service/pkg/jwt"

	"github.com/gofiber/fiber/v2/log"
)

type WarehouseClient struct {
	apiGatewayURL string
	jwtSecretKey  string
	jwtIssuer     string
	httpClient    *http.Client
}

type WarehouseResponse struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Photo   string `json:"photo"`
	Phone   string `json:"phone"`
}

type WarehouseServiceResponse struct {
	Message string            `json:"message"`
	Data    WarehouseResponse `json:"data"`
	Error   string            `json:"error,omitempty"`
}

type WarehouseListResponse struct {
	Message string              `json:"message"`
	Data    []WarehouseResponse `json:"data"`
	Error   string              `json:"error,omitempty"`
}

type WarehouseProductStockResponse struct {
	ID          uint `json:"id"`
	ProductID   uint `json:"product_id"`
	Stock       int  `json:"stock"`
	WarehouseID uint `json:"warehouse_id"`
}

type WarehouseProductStockServiceResponse struct {
	Message string                        `json:"message"`
	Data    WarehouseProductStockResponse `json:"data"`
	Error   string                        `json:"error,omitempty"`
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

// GetWarehouseByID mengambil data warehouse berdasarkan ID melalui API Gateway
func (wc *WarehouseClient) GetWarehouseByID(ctx context.Context, warehouseID uint) (*WarehouseResponse, error) {
	url := fmt.Sprintf("%s/api/v1/warehouses/%d", wc.apiGatewayURL, warehouseID)

	log.Infof("[WarehouseClient] Getting warehouse by ID: %d from API Gateway: %s", warehouseID, url)

	// Generate internal token
	token, err := wc.generateInternalToken()
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to generate token for warehouse %d: %v", warehouseID, err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to create request for warehouse %d: %v", warehouseID, err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := wc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[WarehouseClient] Failed to send request for warehouse %d: %v (duration: %v)", warehouseID, err, duration)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[WarehouseClient] Warehouse %d request completed in %v with status %d", warehouseID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to read response body for warehouse %d: %v", warehouseID, err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[WarehouseClient] Warehouse %d request failed with status %d: %s", warehouseID, resp.StatusCode, string(body))
		return nil, fmt.Errorf("warehouse service returned status %d: %s", resp.StatusCode, string(body))
	}

	var warehouseResp WarehouseServiceResponse
	if err := json.Unmarshal(body, &warehouseResp); err != nil {
		log.Errorf("[WarehouseClient] Failed to unmarshal response for warehouse %d: %v", warehouseID, err)
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[WarehouseClient] Successfully retrieved warehouse %d: %s", warehouseID, warehouseResp.Data.Name)
	return &warehouseResp.Data, nil
}

// GetWarehousesByIDs mengambil multiple warehouses berdasarkan array ID melalui API Gateway
func (wc *WarehouseClient) GetWarehousesByIDs(ctx context.Context, warehouseIDs []uint) ([]WarehouseResponse, error) {
	if len(warehouseIDs) == 0 {
		log.Infof("[WarehouseClient] No warehouse IDs provided, returning empty result")
		return []WarehouseResponse{}, nil
	}

	log.Infof("[WarehouseClient] Getting %d warehouses by IDs: %v", len(warehouseIDs), warehouseIDs)

	// Jika hanya satu warehouse, gunakan endpoint single warehouse
	if len(warehouseIDs) == 1 {
		warehouse, err := wc.GetWarehouseByID(ctx, warehouseIDs[0])
		if err != nil {
			return nil, err
		}
		return []WarehouseResponse{*warehouse}, nil
	}

	// Untuk multiple warehouses, kita akan menggunakan multiple single requests
	var warehouses []WarehouseResponse
	var failedIDs []uint

	for _, id := range warehouseIDs {
		warehouse, err := wc.GetWarehouseByID(ctx, id)
		if err != nil {
			// Log error tapi lanjutkan dengan warehouses yang berhasil diambil
			log.Warnf("[WarehouseClient] Failed to get warehouse %d: %v", id, err)
			failedIDs = append(failedIDs, id)
			continue
		}
		warehouses = append(warehouses, *warehouse)
	}

	if len(failedIDs) > 0 {
		log.Warnf("[WarehouseClient] Failed to get %d warehouses: %v", len(failedIDs), failedIDs)
	}

	log.Infof("[WarehouseClient] Successfully retrieved %d out of %d warehouses", len(warehouses), len(warehouseIDs))
	return warehouses, nil
}

// HealthCheck melakukan health check ke API Gateway
func (wc *WarehouseClient) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", wc.apiGatewayURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := wc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send health check request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API Gateway health check failed with status %d", resp.StatusCode)
	}

	return nil
}

// GetWarehouseProductStock mengambil stock warehouse product berdasarkan warehouse ID dan product ID
func (wc *WarehouseClient) GetWarehouseProductStock(ctx context.Context, warehouseID, productID uint) (*WarehouseProductStockResponse, error) {
	url := fmt.Sprintf("%s/api/v1/warehouses/%d/detail/%d/total-stock", wc.apiGatewayURL, warehouseID, productID)

	log.Infof("[WarehouseClient] Getting warehouse product stock for warehouse %d, product %d from API Gateway: %s", warehouseID, productID, url)

	// Generate internal token
	token, err := wc.generateInternalToken()
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to generate token for warehouse product stock %d/%d: %v", warehouseID, productID, err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to create request for warehouse product stock %d/%d: %v", warehouseID, productID, err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := wc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[WarehouseClient] Failed to send request for warehouse product stock %d/%d: %v (duration: %v)", warehouseID, productID, err, duration)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[WarehouseClient] Warehouse product stock %d/%d request completed in %v with status %d", warehouseID, productID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[WarehouseClient] Failed to read response body for warehouse product stock %d/%d: %v", warehouseID, productID, err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[WarehouseClient] Warehouse product stock %d/%d request failed with status %d: %s", warehouseID, productID, resp.StatusCode, string(body))
		return nil, fmt.Errorf("warehouse service returned status %d: %s", resp.StatusCode, string(body))
	}

	var warehouseProductStockResp WarehouseProductStockServiceResponse
	if err := json.Unmarshal(body, &warehouseProductStockResp); err != nil {
		log.Errorf("[WarehouseClient] Failed to unmarshal response for warehouse product stock %d/%d: %v", warehouseID, productID, err)
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[WarehouseClient] Successfully retrieved warehouse product stock %d/%d: stock=%d", warehouseID, productID, warehouseProductStockResp.Data.Stock)
	return &warehouseProductStockResp.Data, nil
}
