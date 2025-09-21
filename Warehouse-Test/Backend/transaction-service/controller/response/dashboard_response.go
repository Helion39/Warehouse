package response

// DashboardResponse represents the dashboard data response
type DashboardResponse struct {
	TotalRevenue      int64 `json:"total_revenue"`
	TotalTransactions int64 `json:"total_transactions"`
	ProductsSold      int64 `json:"products_sold"`
}

// DashboardByMerchantResponse represents the dashboard data response for specific merchant
type DashboardByMerchantResponse struct {
	DashboardResponse
	Merchant MerchantSummary `json:"merchant"`
}

// ManagerDashboardResponse represents the manager dashboard response
type ManagerDashboardResponse struct {
	DashboardResponse
	// Additional fields for manager if needed
	TotalMerchants int64 `json:"total_merchants"`
	TotalKeepers   int64 `json:"total_keepers"`
}

// KeeperDashboardResponse represents the keeper dashboard response
type KeeperDashboardResponse struct {
	DashboardResponse
	// Additional fields for keeper if needed
	AssignedMerchants []MerchantSummary `json:"assigned_merchants"`
}

// MerchantSummary represents a summary of merchant data
type MerchantSummary struct {
	ID                uint              `json:"id"`
	Name              string            `json:"name"`
	TotalRevenue      int64             `json:"total_revenue"`
	TotalTransactions int64             `json:"total_transactions"`
	ProductsSold      int64             `json:"products_sold"`
	Products          []MerchantProduct `json:"products,omitempty"`
}

// MerchantProduct represents merchant product data in response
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
