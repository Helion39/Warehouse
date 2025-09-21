package midtrans

// MidtransInterface defines the interface for Midtrans payment operations
type MidtransInterface interface {
	CreateTransaction(req CreateTransactionRequest) (*CreateTransactionResponse, error)
	VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool
}

// TransactionItem represents an item in the transaction
type TransactionItem struct {
	ID       string `json:"id"`
	Price    int64  `json:"price"`
	Quantity int32  `json:"quantity"`
	Name     string `json:"name"`
}

// CreateTransactionRequest represents the request to create a Midtrans transaction
type CreateTransactionRequest struct {
	OrderID       string            `json:"order_id"`
	Amount        int64             `json:"amount"`
	Items         []TransactionItem `json:"items"`
	CustomerName  string            `json:"customer_name"`
	CustomerEmail string            `json:"customer_email"`
	CustomerPhone string            `json:"customer_phone"`
	Notes         string            `json:"notes"`
}

// CreateTransactionResponse represents the response from Midtrans
type CreateTransactionResponse struct {
	PaymentToken string `json:"payment_token"`
	OrderID      string `json:"order_id"`
}

// TransactionStatusResponse represents the transaction status from Midtrans
type TransactionStatusResponse struct {
	OrderID           string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	PaymentType       string `json:"payment_type"`
	FraudStatus       string `json:"fraud_status"`
	TransactionID     string `json:"transaction_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	Currency          string `json:"currency"`
	SignatureKey      string `json:"signature_key"`
}
