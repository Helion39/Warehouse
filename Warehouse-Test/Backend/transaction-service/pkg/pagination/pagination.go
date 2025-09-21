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
	MerchantID uint   `json:"merchant_id,omitempty"`
	Status     string `json:"status,omitempty"`
	StartDate  string `json:"start_date,omitempty"`
	EndDate    string `json:"end_date,omitempty"`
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

// ValidateSortOrder memvalidasi sort order
func ValidateSortOrder(sortOrder string) string {
	if sortOrder != "asc" && sortOrder != "desc" {
		return "desc"
	}
	return sortOrder
}

// ValidateSortBy memvalidasi field yang diizinkan untuk sorting
func ValidateSortBy(sortBy string, allowedFields []string) string {
	for _, field := range allowedFields {
		if sortBy == field {
			return sortBy
		}
	}
	return "created_at" // default field
}

// GetAllowedSortFields mengembalikan field yang diizinkan untuk sorting
func GetAllowedSortFields() []string {
	return []string{
		"id",
		"name",
		"phone",
		"email",
		"grand_total",
		"payment_status",
		"created_at",
		"updated_at",
	}
}

// BuildSearchQuery membangun query pencarian
func BuildSearchQuery(search string, searchFields []string) string {
	if search == "" {
		return ""
	}

	// Escape special characters untuk mencegah SQL injection
	// Dalam implementasi nyata, gunakan parameterized query
	return "%" + search + "%"
}
