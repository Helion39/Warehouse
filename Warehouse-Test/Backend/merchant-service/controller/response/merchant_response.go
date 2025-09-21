package response

// MerchantResponse represents the response for merchant data
type MerchantResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Address      string `json:"address"`
	Photo        string `json:"photo"`
	Phone        string `json:"phone"`
	KeeperID     uint   `json:"keeper_id"`
	KeeperName   string `json:"keeper_name,omitempty"`
	ProductCount int    `json:"product_count"`
}

// MerchantWithProductsResponse represents the response for merchant with products
type MerchantWithProductsResponse struct {
	ID               uint              `json:"id"`
	Name             string            `json:"name"`
	Address          string            `json:"address"`
	Photo            string            `json:"photo"`
	Phone            string            `json:"phone"`
	KeeperID         uint              `json:"keeper_id"`
	KeeperName       string            `json:"keeper_name,omitempty"`
	MerchantProducts []MerchantProduct `json:"merchant_products,omitempty"`
}

// MerchantPaginationResponse represents the response for merchant pagination
type MerchantPaginationResponse struct {
	Message    string             `json:"message"`
	Data       []MerchantResponse `json:"data"`
	Pagination PaginationInfo     `json:"pagination"`
}

// PaginationInfo represents pagination information
type PaginationInfo struct {
	CurrentPage  int   `json:"current_page"`
	TotalPages   int   `json:"total_pages"`
	TotalRecords int64 `json:"total_records"`
	Limit        int   `json:"limit"`
	HasNext      bool  `json:"has_next"`
	HasPrev      bool  `json:"has_prev"`
}

// UploadResponse response untuk upload file
type UploadResponse struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Type     string `json:"type"`
}
