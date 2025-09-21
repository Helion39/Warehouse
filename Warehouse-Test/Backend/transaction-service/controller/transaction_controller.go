package controller

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"warehouse-project-go/transaction-service/controller/request"
	"warehouse-project-go/transaction-service/controller/response"
	"warehouse-project-go/transaction-service/model"
	"warehouse-project-go/transaction-service/pkg/midtrans"
	"warehouse-project-go/transaction-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type TransactionControllerInterface interface {
	CreateTransaction(c *fiber.Ctx) error
	GetTransactions(c *fiber.Ctx) error
	MidtransCallback(c *fiber.Ctx) error
}

type TransactionController struct {
	transactionUsecase usecase.TransactionUsecaseInterface
	midtransService    midtrans.MidtransInterface
}

func NewTransactionController(transactionUsecase usecase.TransactionUsecaseInterface, midtransService midtrans.MidtransInterface) TransactionControllerInterface {
	return &TransactionController{
		transactionUsecase: transactionUsecase,
		midtransService:    midtransService,
	}
}

// CreateTransaction membuat transaksi baru dengan integrasi Midtrans
func (tc *TransactionController) CreateTransaction(c *fiber.Ctx) error {
	ctx := context.Background()

	// Get JWT token from Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		log.Errorf("[TransactionController] CreateTransaction - 1: %v", "Authorization header required")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "Authorization header required",
		})
	}

	// Extract Bearer token
	jwtToken := strings.TrimPrefix(authHeader, "Bearer ")

	var req request.CreateTransactionWithProductsRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[TransactionController] CreateTransaction - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// TODO: Add validation when validator is properly configured

	// Generate Order ID
	orderID := fmt.Sprintf("ORDER_%d_%d", time.Now().Unix(), req.MerchantID)

	// Calculate totals
	var subTotal int64
	var items []midtrans.TransactionItem

	for _, product := range req.Products {
		productSubTotal := int64(product.Price) * int64(product.Quantity)
		subTotal += productSubTotal

		items = append(items, midtrans.TransactionItem{
			ID:       strconv.FormatUint(uint64(product.ProductID), 10),
			Price:    int64(product.Price),
			Quantity: int32(product.Quantity),
			Name:     fmt.Sprintf("Product %d", product.ProductID),
		})
	}

	// Calculate tax (assuming 11% PPN)
	taxTotal := int64(float64(subTotal) * 0.11)
	grandTotal := subTotal + taxTotal

	// Create transaction in database
	transaction := model.Transaction{
		Name:          req.Name,
		Phone:         req.Phone,
		Email:         req.Email,
		Address:       req.Address,
		SubTotal:      subTotal,
		TaxTotal:      taxTotal,
		GrandTotal:    grandTotal,
		MerchantID:    req.MerchantID,
		OrderID:       orderID,
		PaymentStatus: model.PaymentStatusPending,
		PaymentMethod: model.PaymentMethodQRIS, // Default to QRIS
		Currency:      "IDR",
		Notes:         req.Notes,
	}

	for _, product := range req.Products {
		transaction.TransactionProducts = append(transaction.TransactionProducts, model.TransactionProduct{
			ProductID: product.ProductID,
			Quantity:  int64(product.Quantity),
			Price:     int64(product.Price),
			SubTotal:  int64(product.Price) * int64(product.Quantity),
			// TransactionID will be set in repository after transaction is created
		})
	}

	// Save transaction to database first
	transactionID, err := tc.transactionUsecase.CreateTransaction(ctx, transaction, jwtToken)
	transaction.ID = uint(transactionID)
	if err != nil {
		log.Errorf("[TransactionController] CreateTransaction - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create transaction",
		})
	}

	// Create Midtrans transaction
	midtransReq := midtrans.CreateTransactionRequest{
		OrderID:       orderID,
		Amount:        int64(grandTotal),
		Items:         items,
		CustomerName:  req.Name,
		CustomerEmail: req.Email,
		CustomerPhone: req.Phone,
		Notes:         req.Notes,
	}

	midtransResp, err := tc.midtransService.CreateTransaction(midtransReq)
	if err != nil {
		log.Errorf("[TransactionController] CreateTransaction - 4: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create payment",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": fiber.Map{
			"payment_token": midtransResp.PaymentToken,
			"order_id":      midtransResp.OrderID,
		},
		"message": "Transaction created successfully",
	})
}

// MidtransCallback menangani callback dari Midtrans
func (tc *TransactionController) MidtransCallback(c *fiber.Ctx) error {
	ctx := context.Background()

	var req request.MidtransCallbackRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[TransactionController] MidtransCallback - Parse body error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	// Get transaction by Order ID
	_, err := tc.transactionUsecase.GetTransactionByOrderID(ctx, req.OrderID)
	if err != nil {
		log.Errorf("[TransactionController] MidtransCallback - Transaction not found: %v", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Transaction not found",
		})
	}

	// Update payment status
	paymentStatus := req.TransactionStatus
	if req.TransactionStatus == "capture" || req.TransactionStatus == "settlement" {
		paymentStatus = model.PaymentStatusSuccess
	} else if req.TransactionStatus == "deny" || req.TransactionStatus == "expire" || req.TransactionStatus == "cancel" {
		paymentStatus = model.PaymentStatusFailed
	}

	// Ensure payment method is QRIS
	paymentMethod := model.PaymentMethodQRIS
	if req.PaymentType != "qris" {
		log.Warnf("[TransactionController] MidtransCallback - Unexpected payment type: %s, defaulting to QRIS", req.PaymentType)
	}

	err = tc.transactionUsecase.UpdatePaymentStatus(ctx, req.OrderID, paymentStatus, paymentMethod, req.TransactionID, req.FraudStatus)
	if err != nil {
		log.Errorf("[TransactionController] MidtransCallback - Update error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update payment status",
		})
	}

	return c.JSON(response.MidtransCallbackResponse{
		OrderID:           req.OrderID,
		TransactionStatus: req.TransactionStatus,
		PaymentType:       req.PaymentType,
		FraudStatus:       req.FraudStatus,
		TransactionID:     req.TransactionID,
		StatusCode:        req.StatusCode,
		Message:           "Callback processed successfully",
	})
}

// GetTransactions mengambil semua transaksi dengan data product yang lengkap
func (tc *TransactionController) GetTransactions(c *fiber.Ctx) error {
	ctx := context.Background()

	// Get JWT token from Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		log.Errorf("[TransactionController] GetTransactions - Authorization header required")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "Authorization header required",
		})
	}

	// Extract Bearer token
	jwtToken := strings.TrimPrefix(authHeader, "Bearer ")

	query := request.GetAllTransactionsRequest{}
	if err := c.QueryParser(&query); err != nil {
		log.Errorf("[TransactionController] GetTransactions - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.Limit == 0 {
		query.Limit = 10
	}

	// Get transactions from usecase
	transactions, total, err := tc.transactionUsecase.GetTransactions(ctx, query, jwtToken)
	if err != nil {
		log.Errorf("[TransactionController] GetTransactions - Failed to get transactions: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get transactions",
		})
	}

	// Convert to response format
	var transactionResponses []response.TransactionResponse
	for _, transaction := range transactions {
		var transactionProductResponses []response.TransactionProductResponse
		for _, tp := range transaction.TransactionProducts {
			transactionProductResponses = append(transactionProductResponses, response.TransactionProductResponse{
				ID:            tp.ID,
				ProductID:     tp.ProductID,
				ProductName:   tp.ProductName,
				ProductPhoto:  tp.ProductPhoto,
				ProductAbout:  tp.ProductAbout,
				Quantity:      tp.Quantity,
				Price:         tp.Price,
				SubTotal:      tp.SubTotal,
				TransactionID: tp.TransactionID,
				Category: struct {
					ID    uint   `json:"id"`
					Name  string `json:"name"`
					Photo string `json:"photo"`
				}{
					ID:    tp.ProductCategoryID,
					Name:  tp.ProductCategoryName,
					Photo: tp.ProductCategoryPhoto,
				},
			})
		}

		transactionResponses = append(transactionResponses, response.TransactionResponse{
			ID:                  transaction.ID,
			Name:                transaction.Name,
			Phone:               transaction.Phone,
			Email:               transaction.Email,
			Address:             transaction.Address,
			SubTotal:            transaction.SubTotal,
			TaxTotal:            transaction.TaxTotal,
			GrandTotal:          transaction.GrandTotal,
			MerchantID:          transaction.MerchantID,
			MerchantName:        transaction.MerchantName,
			PaymentStatus:       transaction.PaymentStatus,
			PaymentMethod:       transaction.PaymentMethod,
			TransactionCode:     transaction.TransactionCode,
			OrderID:             transaction.OrderID,
			Notes:               transaction.Notes,
			TransactionProducts: transactionProductResponses,
		})
	}

	// Calculate pagination info
	totalPages := int((total + int64(query.Limit) - 1) / int64(query.Limit))
	hasNext := query.Page < totalPages
	hasPrev := query.Page > 1

	pagination := response.PaginationResponse{
		CurrentPage:  query.Page,
		TotalPages:   totalPages,
		TotalRecords: total,
		Limit:        query.Limit,
		HasNext:      hasNext,
		HasPrev:      hasPrev,
	}

	return c.JSON(response.GetAllTransactionsResponse{
		Transactions: transactionResponses,
		Pagination:   pagination,
	})
}
