package response

type ProductResponse struct {
	ID        uint             `json:"id"`
	Name      string           `json:"name"`
	Barcode   string           `json:"barcode"`
	About     string           `json:"about"`
	Price     float64          `json:"price"`
	Thumbnail string           `json:"thumbnail"`
	IsPopular bool             `json:"is_popular"`
	Category  CategoryResponse `json:"category"`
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

// GetAllProductsResponse response untuk GetAllProducts dengan pagination
type GetAllProductsResponse struct {
	Products   []ProductResponse  `json:"products"`
	Pagination PaginationResponse `json:"pagination"`
}
