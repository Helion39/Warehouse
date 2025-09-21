package request

// MerchantProductCreateRequest represents the request for creating a new merchant product
type MerchantProductCreateRequest struct {
	MerchantID  uint `json:"merchant_id" validate:"required"`
	ProductID   uint `json:"product_id" validate:"required"`
	Stock       int  `json:"stock" validate:"required,min=0"`
	WarehouseID uint `json:"warehouse_id" validate:"required"`
}

// MerchantProductUpdateRequest represents the request for updating a merchant product
type MerchantProductUpdateRequest struct {
	Stock       int  `json:"stock" validate:"required,min=0"`
	WarehouseID uint `json:"warehouse_id" validate:"required"`
}

// GetMerchantProductsRequest request untuk mengambil semua merchant products dengan pagination
type GetMerchantProductsRequest struct {
	Page       int    `query:"page" validate:"omitempty,min=1"`
	Limit      int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Search     string `query:"search" validate:"omitempty"`
	SortBy     string `query:"sort_by" validate:"omitempty,oneof=id merchant_id product_id stock warehouse_id created_at updated_at"`
	SortOrder  string `query:"sort_order" validate:"omitempty,oneof=asc desc"`
	MerchantID uint   `query:"merchant_id" validate:"omitempty"`
	ProductID  uint   `query:"product_id" validate:"omitempty"`
}
