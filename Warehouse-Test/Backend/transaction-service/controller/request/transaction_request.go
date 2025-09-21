package request

// GetAllTransactionsRequest request untuk mengambil semua transaction dengan pagination
type GetAllTransactionsRequest struct {
	Page       int    `form:"page" query:"page" validate:"omitempty,min=1"`
	Limit      int    `form:"limit" query:"limit" validate:"omitempty,min=1,max=100"`
	Search     string `form:"search" query:"search" validate:"omitempty"`
	SortBy     string `form:"sort_by" query:"sort_by" validate:"omitempty,oneof=id name created_at"`
	SortOrder  string `form:"sort_order" query:"sort_order" validate:"omitempty,oneof=asc desc"`
	MerchantID string `form:"merchant_id" query:"merchant_id" validate:"omitempty"`
}

// CreateTransactionRequest request untuk membuat transaksi baru
type CreateTransactionRequest struct {
	Name       string `json:"name" validate:"required"`
	Phone      string `json:"phone" validate:"required"`
	Email      string `json:"email" validate:"required,email"`
	Address    string `json:"address" validate:"required"`
	MerchantID uint   `json:"merchant_id" validate:"required"`
	Notes      string `json:"notes" validate:"omitempty"`
	Currency   string `json:"currency" validate:"omitempty,oneof=IDR"`
}

// CreateTransactionProductRequest request untuk item produk dalam transaksi
type CreateTransactionProductRequest struct {
	ProductID uint  `json:"product_id" validate:"required"`
	Quantity  int64 `json:"quantity" validate:"required,min=1"`
	Price     int64 `json:"price" validate:"required,min=1"`
}

// CreateTransactionWithProductsRequest request untuk membuat transaksi dengan produk
type CreateTransactionWithProductsRequest struct {
	CreateTransactionRequest
	Products []CreateTransactionProductRequest `json:"products" validate:"required,min=1,dive"`
}

// UpdatePaymentStatusRequest request untuk update status pembayaran
type UpdatePaymentStatusRequest struct {
	PaymentStatus string `json:"payment_status" validate:"required,oneof=pending success failed expired cancel"`
	PaymentMethod string `json:"payment_method" validate:"omitempty,oneof=qris"`
	TransactionID string `json:"transaction_id" validate:"omitempty"`
	FraudStatus   string `json:"fraud_status" validate:"omitempty,oneof=accept deny challenge"`
}

// MidtransCallbackRequest request untuk callback dari Midtrans
type MidtransCallbackRequest struct {
	OrderID           string `json:"order_id" validate:"required"`
	TransactionStatus string `json:"transaction_status" validate:"required"`
	PaymentType       string `json:"payment_type" validate:"required"`
	FraudStatus       string `json:"fraud_status" validate:"required"`
	TransactionID     string `json:"transaction_id" validate:"required"`
	StatusCode        string `json:"status_code" validate:"required"`
	SignatureKey      string `json:"signature_key" validate:"required"`
}
