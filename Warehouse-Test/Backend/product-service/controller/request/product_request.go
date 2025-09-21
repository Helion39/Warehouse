package request

type CreateProductRequest struct {
	Name       string  `json:"name" validate:"required"`
	Barcode    string  `json:"barcode" validate:"required"`
	About      string  `json:"about" validate:"required"`
	Price      float64 `json:"price" validate:"required"`
	CategoryID uint    `json:"category_id" validate:"required"`
	Thumbnail  string  `json:"thumbnail" validate:"required"`
	IsPopular  bool    `json:"is_popular"`
}

// GetAllProductsRequest request untuk mengambil semua product dengan pagination
type GetAllProductsRequest struct {
	Page      int    `query:"page" validate:"omitempty,min=1"`
	Limit     int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Search    string `query:"search" validate:"omitempty"`
	SortBy    string `query:"sort_by" validate:"omitempty,oneof=id name price created_at"`
	SortOrder string `query:"sort_order" validate:"omitempty,oneof=asc desc"`
}
