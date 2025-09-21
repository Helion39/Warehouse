package response

import "time"

// MerchantProductResponse represents the response for merchant product data
type MerchantProductResponse struct {
	ID          uint      `json:"id"`
	MerchantID  uint      `json:"merchant_id"`
	ProductID   uint      `json:"product_id"`
	Stock       int       `json:"stock"`
	WarehouseID uint      `json:"warehouse_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relations
	Merchant MerchantResponse `json:"merchant,omitempty"`
}

// MerchantProductWithDetailsResponse represents the response for merchant product with related data
type MerchantProductWithDetailsResponse struct {
	ID            uint      `json:"id"`
	MerchantID    uint      `json:"merchant_id"`
	ProductID     uint      `json:"product_id"`
	Stock         int       `json:"stock"`
	WarehouseID   uint      `json:"warehouse_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	MerchantName  string    `json:"merchant_name,omitempty"`
	ProductName   string    `json:"product_name,omitempty"`
	WarehouseName string    `json:"warehouse_name,omitempty"`
}

// MerchantProduct represents the response for merchant product with full product and warehouse details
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

// PaginationResponse response untuk pagination
type PaginationResponse struct {
	CurrentPage  int   `json:"current_page"`
	TotalPages   int   `json:"total_pages"`
	TotalRecords int64 `json:"total_records"`
	Limit        int   `json:"limit"`
	HasNext      bool  `json:"has_next"`
	HasPrev      bool  `json:"has_prev"`
}

// GetAllMerchantProductsResponse response untuk GetAllMerchantProducts dengan pagination
type GetAllMerchantProductsResponse struct {
	MerchantProducts []MerchantProduct  `json:"merchant_products"`
	Pagination       PaginationResponse `json:"pagination"`
}

type ProductTotalStockResponse struct {
	ProductID  uint `json:"product_id"`
	TotalStock int  `json:"total_stock"`
}
