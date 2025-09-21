package request

// MerchantCreateRequest represents the request for creating a new merchant
type MerchantCreateRequest struct {
	Name     string `json:"name" validate:"required"`
	Address  string `json:"address" validate:"required"`
	Photo    string `json:"photo"`
	Phone    string `json:"phone" validate:"required"`
	KeeperID uint   `json:"keeper_id" validate:"required"`
}

// MerchantUpdateRequest represents the request for updating a merchant
type MerchantUpdateRequest struct {
	Name     string `json:"name" validate:"required"`
	Address  string `json:"address" validate:"required"`
	Photo    string `json:"photo"`
	Phone    string `json:"phone" validate:"required"`
	KeeperID uint   `json:"keeper_id" validate:"required"`
}
