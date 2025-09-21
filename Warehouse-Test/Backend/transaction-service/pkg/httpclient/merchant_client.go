package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2/log"
)

// MerchantClientInterface defines the interface for merchant service client
type MerchantClientInterface interface {
	GetMerchantsByKeeperID(ctx context.Context, keeperID uint, jwtToken string) ([]Merchant, error)
	GetMerchantByID(ctx context.Context, merchantID uint, jwtToken string) (*Merchant, error)
	GetManagerStats(ctx context.Context, jwtToken string) (int64, int64, error)
	GetMerchantProducts(ctx context.Context, merchantID uint, jwtToken string) ([]MerchantProduct, error)
	GetMerchantProductStock(ctx context.Context, merchantID uint, productID uint, jwtToken string) (*MerchantProduct, error)
}

// Merchant represents merchant data
type Merchant struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	KeeperID uint   `json:"keeper_id"`
}

// MerchantProduct represents merchant product data
type MerchantProduct struct {
	ID                   uint   `json:"id"`
	MerchantID           uint   `json:"merchant_id"`
	ProductID            uint   `json:"product_id"`
	ProductName          string `json:"product_name"`
	ProductAbout         string `json:"product_about"`
	ProductPhoto         string `json:"product_photo"`
	ProductPrice         int    `json:"product_price"`
	ProductCategory      string `json:"product_category"`
	ProductCategoryPhoto string `json:"product_category_photo"`
	Stock                int    `json:"stock"`
	WarehouseID          uint   `json:"warehouse_id"`
	WarehouseName        string `json:"warehouse_name"`
	WarehousePhoto       string `json:"warehouse_photo"`
	WarehousePhone       string `json:"warehouse_phone"`
}

// MerchantClient implements MerchantClientInterface
type MerchantClient struct {
	apiGatewayURL string
	httpClient    *http.Client
}

// NewMerchantClient creates a new merchant client
func NewMerchantClient(apiGatewayURL string) MerchantClientInterface {
	return &MerchantClient{
		apiGatewayURL: apiGatewayURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetMerchantsByKeeperID gets merchants assigned to a specific keeper
func (mc *MerchantClient) GetMerchantsByKeeperID(ctx context.Context, keeperID uint, jwtToken string) ([]Merchant, error) {
	url := fmt.Sprintf("%s/api/v1/merchants?keeper_id=%d", mc.apiGatewayURL, keeperID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantsByKeeperID - 1: %v", err)
		return nil, err
	}

	// Add required headers for API Gateway
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("X-Internal-Request", "true")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")

	resp, err := mc.httpClient.Do(req)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantsByKeeperID - 2: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] GetMerchantsByKeeperID - 3: %v", resp.StatusCode)
		return nil, fmt.Errorf("merchant service returned status: %d", resp.StatusCode)
	}

	var response struct {
		Data []Merchant `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Errorf("[MerchantClient] GetMerchantsByKeeperID - 4: %v", err)
		return nil, err
	}

	return response.Data, nil
}

// GetMerchantByID gets a specific merchant by ID
func (mc *MerchantClient) GetMerchantByID(ctx context.Context, merchantID uint, jwtToken string) (*Merchant, error) {
	url := fmt.Sprintf("%s/api/v1/merchants/%d", mc.apiGatewayURL, merchantID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantByID - 1: %v", err)
		return nil, err
	}

	// Add required headers for API Gateway
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("X-Internal-Request", "true")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")

	resp, err := mc.httpClient.Do(req)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantByID - 2: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] GetMerchantByID - 3: %v", resp.StatusCode)
		return nil, fmt.Errorf("merchant service returned status: %d", resp.StatusCode)
	}

	var response struct {
		Data Merchant `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Errorf("[MerchantClient] GetMerchantByID - 4: %v", err)
		return nil, err
	}

	return &response.Data, nil
}

// GetManagerStats gets statistics for manager dashboard
func (mc *MerchantClient) GetManagerStats(ctx context.Context, jwtToken string) (int64, int64, error) {
	url := fmt.Sprintf("%s/api/v1/merchants/stats", mc.apiGatewayURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] GetManagerStats - 1: %v", err)
		return 0, 0, err
	}

	// Add required headers for API Gateway
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("X-Internal-Request", "true")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")

	resp, err := mc.httpClient.Do(req)
	if err != nil {
		log.Errorf("[MerchantClient] GetManagerStats - 2: %v", err)
		return 0, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] GetManagerStats - 3: %v", resp.StatusCode)
		return 0, 0, fmt.Errorf("merchant service returned status: %d", resp.StatusCode)
	}

	var response struct {
		Data struct {
			TotalMerchants int64 `json:"total_merchants"`
			TotalKeepers   int64 `json:"total_keepers"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Errorf("[MerchantClient] GetManagerStats - 4: %v", err)
		return 0, 0, err
	}

	return response.Data.TotalMerchants, response.Data.TotalKeepers, nil
}

// GetMerchantProducts gets products for a specific merchant
func (mc *MerchantClient) GetMerchantProducts(ctx context.Context, merchantID uint, jwtToken string) ([]MerchantProduct, error) {
	url := fmt.Sprintf("%s/api/v1/merchant-products?merchant_id=%d", mc.apiGatewayURL, merchantID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantProducts - 1: %v", err)
		return nil, err
	}

	// Add required headers for API Gateway
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("X-Internal-Request", "true")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")

	resp, err := mc.httpClient.Do(req)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantProducts - 2: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] GetMerchantProducts - 3: %v", resp.StatusCode)
		return nil, fmt.Errorf("merchant service returned status: %d", resp.StatusCode)
	}

	var response struct {
		Data struct {
			MerchantProducts []MerchantProduct `json:"merchant_products"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Errorf("[MerchantClient] GetMerchantProducts - 4: %v", err)
		return nil, err
	}

	return response.Data.MerchantProducts, nil
}

// GetMerchantProductStock gets stock information for a specific product in a merchant
func (mc *MerchantClient) GetMerchantProductStock(ctx context.Context, merchantID uint, productID uint, jwtToken string) (*MerchantProduct, error) {
	url := fmt.Sprintf("%s/api/v1/merchant-products?merchant_id=%d&product_id=%d", mc.apiGatewayURL, merchantID, productID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantProductStock - 1: %v", err)
		return nil, err
	}

	// Add required headers for API Gateway
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("X-Internal-Request", "true")
	req.Header.Set("X-Gateway", "warehouse-api-gateway")

	resp, err := mc.httpClient.Do(req)
	if err != nil {
		log.Errorf("[MerchantClient] GetMerchantProductStock - 2: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Errorf("[MerchantClient] GetMerchantProductStock - 3: %v", resp.StatusCode)
		return nil, fmt.Errorf("merchant service returned status: %d", resp.StatusCode)
	}

	var response struct {
		Data struct {
			MerchantProducts []MerchantProduct `json:"merchant_products"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Errorf("[MerchantClient] GetMerchantProductStock - 4: %v", err)
		return nil, err
	}

	// Find the specific product by product_id
	for _, product := range response.Data.MerchantProducts {
		if product.ProductID == productID {
			log.Infof("[MerchantClient] GetMerchantProductStock - Found product %d with stock %d", productID, product.Stock)
			return &product, nil
		}
	}

	log.Errorf("[MerchantClient] GetMerchantProductStock - Product %d not found for merchant %d", productID, merchantID)
	return nil, fmt.Errorf("product %d not found for merchant %d", productID, merchantID)
}
