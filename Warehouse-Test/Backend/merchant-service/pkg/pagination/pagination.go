package pagination

import (
	"math"
)

// PaginationParams parameter untuk pagination
type PaginationParams struct {
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	Search     string `json:"search"`
	SortBy     string `json:"sort_by"`
	SortOrder  string `json:"sort_order"`
	MerchantID uint   `query:"merchant_id" validate:"omitempty"`
	ProductID  uint   `query:"product_id" validate:"omitempty"`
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

// ValidateAndSetDefaults memvalidasi dan mengatur default values untuk pagination
func ValidateAndSetDefaults(params *PaginationParams) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 10
	}
	if params.Limit > 100 {
		params.Limit = 100
	}
	if params.SortBy == "" {
		params.SortBy = "created_at"
	}
	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}
}

// CalculatePagination menghitung informasi pagination
func CalculatePagination(page, limit int, totalRecords int64) PaginationResponse {
	totalPages := int(math.Ceil(float64(totalRecords) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return PaginationResponse{
		CurrentPage:  page,
		TotalPages:   totalPages,
		TotalRecords: totalRecords,
		Limit:        limit,
		HasNext:      page < totalPages,
		HasPrev:      page > 1,
	}
}

// GetOffset menghitung offset untuk database query
func GetOffset(page, limit int) int {
	return (page - 1) * limit
}
