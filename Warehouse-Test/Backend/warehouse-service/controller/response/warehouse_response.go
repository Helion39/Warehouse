package response

type WarehouseResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Address      string `json:"address"`
	Photo        string `json:"photo"`
	Phone        string `json:"phone"`
	CountProduct int    `json:"count_product"`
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

// GetAllWarehousesResponse response untuk GetAllWarehouses dengan pagination
type GetAllWarehousesResponse struct {
	Warehouses []WarehouseResponse `json:"warehouses"`
	Pagination PaginationResponse  `json:"pagination"`
}

type WarehouseProduct struct {
	ID                   uint   `json:"id"`
	ProductID            uint   `json:"product_id"`
	ProductName          string `json:"product_name"`
	ProductAbout         string `json:"product_about"`
	ProductPhoto         string `json:"product_photo"`
	ProductPrice         int    `json:"product_price"`
	ProductCategory      string `json:"product_category"`
	ProductCategoryPhoto string `json:"product_category_photo"`
	Stock                int    `json:"stock"`
}

type DetailWarehouseResponse struct {
	ID               uint               `json:"id"`
	Name             string             `json:"name"`
	Address          string             `json:"address"`
	Photo            string             `json:"photo"`
	Phone            string             `json:"phone"`
	WarehouseProduct []WarehouseProduct `json:"warehouse_product"`
}

type DetailWarehouseProductByIDResponse struct {
	ID             uint   `json:"id"`
	ProductID      uint   `json:"product_id"`
	ProductName    string `json:"product_name"`
	ProductPhoto   string `json:"product_photo"`
	ProductPrice   int    `json:"product_price"`
	Stock          int    `json:"stock"`
	WarehouseName  string `json:"warehouse_name"`
	WarehousePhoto string `json:"warehouse_photo"`
	WarehousePhone string `json:"warehouse_phone"`
}

type ProductTotalStockResponse struct {
	ProductID  uint `json:"product_id"`
	TotalStock int  `json:"total_stock"`
}
