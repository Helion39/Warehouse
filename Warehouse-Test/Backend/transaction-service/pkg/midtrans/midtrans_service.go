package midtrans

import (
	"crypto/sha512"
	"fmt"

	"github.com/gofiber/fiber/v2/log"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

// MidtransService handles Midtrans payment integration
type MidtransService struct {
	serverKey    string
	clientKey    string
	merchantID   string
	isProduction bool
}

// NewMidtransService creates a new Midtrans service instance
func NewMidtransService(serverKey, clientKey, merchantID string, isProduction bool) MidtransInterface {
	return &MidtransService{
		serverKey:    serverKey,
		clientKey:    clientKey,
		merchantID:   merchantID,
		isProduction: isProduction,
	}
}

// CreateTransaction creates a new transaction in Midtrans
func (m *MidtransService) CreateTransaction(req CreateTransactionRequest) (*CreateTransactionResponse, error) {
	// Generate token (in real implementation, this would call Midtrans API)
	midtrans.ServerKey = m.serverKey
	if m.isProduction {
		midtrans.Environment = midtrans.EnvironmentType(midtrans.Production)
	} else {
		midtrans.Environment = midtrans.EnvironmentType(midtrans.Sandbox)
	}

	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  req.OrderID,
			GrossAmt: req.Amount,
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: req.CustomerName,
			Email: req.CustomerEmail,
		},
	}

	snapRes, err := snap.CreateTransaction(snapReq)
	if err != nil {
		log.Errorf("[MidtransClient-1] Failed to create transaction: %v", err)
		return nil, err
	}

	return &CreateTransactionResponse{
		PaymentToken: snapRes.Token,
		OrderID:      req.OrderID,
	}, nil
}

// VerifySignature verifies the signature from Midtrans callback
func (m *MidtransService) VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool {
	// Create signature string
	signatureStr := orderID + statusCode + grossAmount + m.serverKey

	// Hash the signature string
	hash := sha512.Sum512([]byte(signatureStr))
	expectedSignature := fmt.Sprintf("%x", hash)

	return signatureKey == expectedSignature
}
