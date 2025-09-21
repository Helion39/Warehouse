package response

type CategoryResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Tagline      string `json:"tagline"`
	Photo        string `json:"photo"`
	CountProduct int    `json:"count_product"`
}

// GetAllCategoriesResponse response untuk GetAllCategories dengan pagination
type GetAllCategoriesResponse struct {
	Categories []CategoryResponse `json:"categories"`
	Pagination PaginationResponse `json:"pagination"`
}
