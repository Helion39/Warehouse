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

type ProductClient struct {
	apiGatewayURL string
	jwtSecretKey  string
	jwtIssuer     string
	httpClient    *http.Client
}

type ProductResponse struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Barcode   string `json:"barcode"`
	About     string `json:"about"`
	Price     int64  `json:"price"`
	Thumbnail string `json:"thumbnail"`
	Category  struct {
		ID    uint   `json:"id"`
		Name  string `json:"name"`
		Photo string `json:"photo"`
	} `json:"category"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ProductServiceResponse struct {
	Message string          `json:"message"`
	Data    ProductResponse `json:"data"`
	Error   string          `json:"error,omitempty"`
}

type ProductListResponse struct {
	Message string            `json:"message"`
	Data    []ProductResponse `json:"data"`
	Error   string            `json:"error,omitempty"`
}

func NewProductClient(apiGatewayURL, jwtSecretKey, jwtIssuer string) *ProductClient {
	return &ProductClient{
		apiGatewayURL: apiGatewayURL,
		jwtSecretKey:  jwtSecretKey,
		jwtIssuer:     jwtIssuer,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// generateInternalToken menghasilkan JWT token untuk komunikasi internal
func (pc *ProductClient) generateInternalToken() (string, error) {
	config := jwt.JWTConfig{
		SecretKey: pc.jwtSecretKey,
		Issuer:    pc.jwtIssuer,
		Duration:  1 * time.Hour, // Token valid untuk 1 jam
	}

	return jwt.GenerateInternalToken(config)
}

// GetProductByID mengambil data product berdasarkan ID melalui API Gateway
func (pc *ProductClient) GetProductByID(ctx context.Context, productID uint) (*ProductResponse, error) {
	url := fmt.Sprintf("%s/api/v1/products/%d", pc.apiGatewayURL, productID)

	log.Infof("[ProductClient] Getting product by ID: %d from API Gateway: %s", productID, url)

	// Generate internal token
	token, err := pc.generateInternalToken()
	if err != nil {
		log.Errorf("[ProductClient] Failed to generate token for product %d: %v", productID, err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[ProductClient] Failed to create request for product %d: %v", productID, err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := pc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[ProductClient] Failed to send request for product %d: %v (duration: %v)", productID, err, duration)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[ProductClient] Product %d request completed in %v with status %d", productID, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[ProductClient] Failed to read response body for product %d: %v", productID, err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[ProductClient] Product %d request failed with status %d: %s", productID, resp.StatusCode, string(body))
		return nil, fmt.Errorf("product service returned status %d: %s", resp.StatusCode, string(body))
	}

	var productResp ProductServiceResponse
	if err := json.Unmarshal(body, &productResp); err != nil {
		log.Errorf("[ProductClient] Failed to unmarshal response for product %d: %v", productID, err)
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[ProductClient] Successfully retrieved product %d: %s", productID, productResp.Data.Name)
	return &productResp.Data, nil
}

// GetProductByBarcode mengambil data product berdasarkan barcode melalui API Gateway
func (pc *ProductClient) GetProductByBarcode(ctx context.Context, barcode string) (*ProductResponse, error) {
	url := fmt.Sprintf("%s/api/v1/products/barcode/%s", pc.apiGatewayURL, barcode)

	log.Infof("[ProductClient] Getting product by barcode: %s from API Gateway: %s", barcode, url)

	// Generate internal token
	token, err := pc.generateInternalToken()
	if err != nil {
		log.Errorf("[ProductClient] Failed to generate token for barcode %s: %v", barcode, err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[ProductClient] Failed to create request for barcode %s: %v", barcode, err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	start := time.Now()
	resp, err := pc.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Errorf("[ProductClient] Failed to send request for barcode %s: %v (duration: %v)", barcode, err, duration)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Infof("[ProductClient] Barcode %s request completed in %v with status %d", barcode, duration, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("[ProductClient] Failed to read response body for barcode %s: %v", barcode, err)
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[ProductClient] Barcode %s request failed with status %d: %s", barcode, resp.StatusCode, string(body))
		return nil, fmt.Errorf("product service returned status %d: %s", resp.StatusCode, string(body))
	}

	var productResp ProductServiceResponse
	if err := json.Unmarshal(body, &productResp); err != nil {
		log.Errorf("[ProductClient] Failed to unmarshal response for barcode %s: %v", barcode, err)
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Infof("[ProductClient] Successfully retrieved product with barcode %s: %s", barcode, productResp.Data.Name)
	return &productResp.Data, nil
}

// GetProductsByIDs mengambil multiple products berdasarkan array ID melalui API Gateway
func (pc *ProductClient) GetProductsByIDs(ctx context.Context, productIDs []uint) ([]ProductResponse, error) {
	if len(productIDs) == 0 {
		log.Infof("[ProductClient] No product IDs provided, returning empty result")
		return []ProductResponse{}, nil
	}

	log.Infof("[ProductClient] Getting %d products by IDs: %v", len(productIDs), productIDs)

	// Jika hanya satu product, gunakan endpoint single product
	if len(productIDs) == 1 {
		product, err := pc.GetProductByID(ctx, productIDs[0])
		if err != nil {
			return nil, err
		}
		return []ProductResponse{*product}, nil
	}

	// Untuk multiple products, kita bisa menggunakan endpoint list dengan filter
	// Atau membuat batch request jika product-service mendukungnya
	// Untuk sementara, kita akan menggunakan multiple single requests
	var products []ProductResponse
	var failedIDs []uint

	for _, id := range productIDs {
		product, err := pc.GetProductByID(ctx, id)
		if err != nil {
			// Log error tapi lanjutkan dengan products yang berhasil diambil
			log.Warnf("[ProductClient] Failed to get product %d: %v", id, err)
			failedIDs = append(failedIDs, id)
			continue
		}
		products = append(products, *product)
	}

	if len(failedIDs) > 0 {
		log.Warnf("[ProductClient] Failed to get %d products: %v", len(failedIDs), failedIDs)
	}

	log.Infof("[ProductClient] Successfully retrieved %d out of %d products", len(products), len(productIDs))
	return products, nil
}

// GetProducts mengambil list products dengan pagination melalui API Gateway
func (pc *ProductClient) GetProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]ProductResponse, error) {
	url := fmt.Sprintf("%s/api/v1/products?page=%d&limit=%d", pc.apiGatewayURL, page, limit)

	if search != "" {
		url += fmt.Sprintf("&search=%s", search)
	}
	if sortBy != "" {
		url += fmt.Sprintf("&sort_by=%s", sortBy)
	}
	if sortOrder != "" {
		url += fmt.Sprintf("&sort_order=%s", sortOrder)
	}

	// Generate internal token
	token, err := pc.generateInternalToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Internal-Request", "true")

	resp, err := pc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned status %d: %s", resp.StatusCode, string(body))
	}

	var productsResp ProductListResponse
	if err := json.Unmarshal(body, &productsResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return productsResp.Data, nil
}

// HealthCheck melakukan health check ke API Gateway
func (pc *ProductClient) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", pc.apiGatewayURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := pc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send health check request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API Gateway health check failed with status %d", resp.StatusCode)
	}

	return nil
}
