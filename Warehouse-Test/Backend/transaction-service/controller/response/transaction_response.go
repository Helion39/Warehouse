package response

// TransactionResponse represents the transaction response
type TransactionResponse struct {
	ID                  uint                         `json:"id"`
	Name                string                       `json:"name" `
	Phone               string                       `json:"phone" `
	Email               string                       `json:"email" `
	Address             string                       `json:"address" `
	SubTotal            int64                        `json:"sub_total" `
	TaxTotal            int64                        `json:"tax_total" `
	GrandTotal          int64                        `json:"grand_total" `
	MerchantID          uint                         `json:"merchant_id" `
	MerchantName        string                       `json:"merchant_name" `
	PaymentStatus       string                       `json:"payment_status" `
	PaymentMethod       string                       `json:"payment_method" `
	TransactionCode     string                       `json:"transaction_code" `
	OrderID             string                       `json:"order_id" `
	Notes               string                       `json:"notes" `
	TransactionProducts []TransactionProductResponse `json:"transaction_products" `
}

// TransactionProductResponse represents the transaction product response
type TransactionProductResponse struct {
	ID            uint   `json:"id"`
	ProductID     uint   `json:"product_id"`
	ProductName   string `json:"product_name"`
	ProductPhoto  string `json:"product_photo"`
	ProductAbout  string `json:"product_about"`
	Quantity      int64  `json:"quantity"`
	Price         int64  `json:"price"`
	SubTotal      int64  `json:"sub_total"`
	TransactionID uint   `json:"transaction_id"`
	Category      struct {
		ID    uint   `json:"id"`
		Name  string `json:"name"`
		Photo string `json:"photo"`
	} `json:"category"`
}

// CreateTransactionResponse represents the response for creating a transaction
type CreateTransactionResponse struct {
	Data    TransactionResponse `json:"data"`
	Message string              `json:"message"`
}

// UpdatePaymentStatusResponse represents the response for updating payment status
type UpdatePaymentStatusResponse struct {
	Transaction TransactionResponse `json:"transaction"`
	Message     string              `json:"message"`
}

// MidtransCallbackResponse represents the response for Midtrans callback
type MidtransCallbackResponse struct {
	OrderID           string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	PaymentType       string `json:"payment_type"`
	FraudStatus       string `json:"fraud_status"`
	TransactionID     string `json:"transaction_id"`
	StatusCode        string `json:"status_code"`
	Message           string `json:"message"`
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

// GetAllTransactionsResponse response untuk GetAllTransactions dengan pagination
type GetAllTransactionsResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Pagination   PaginationResponse    `json:"pagination"`
}

// TransactionListResponse represents the response for transaction list with pagination (legacy)
type TransactionListResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Total        int64                 `json:"total"`
	Page         int                   `json:"page"`
	Limit        int                   `json:"limit"`
	TotalPages   int                   `json:"total_pages"`
}
