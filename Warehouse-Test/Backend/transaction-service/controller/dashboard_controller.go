package controller

import (
	"context"
	"strconv"
	"strings"

	"warehouse-project-go/transaction-service/controller/request"
	responsePkg "warehouse-project-go/transaction-service/controller/response"
	"warehouse-project-go/transaction-service/pkg/errors"
	paginationPkg "warehouse-project-go/transaction-service/pkg/pagination"
	"warehouse-project-go/transaction-service/pkg/validator"
	"warehouse-project-go/transaction-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type DashboardControllerInterface interface {
	GetTransactions(c *fiber.Ctx) error
	GetTransactionByMerchants(c *fiber.Ctx) error
	GetManagerDashboard(c *fiber.Ctx) error
	GetKeeperDashboard(c *fiber.Ctx) error
	GetDashboardByMerchant(c *fiber.Ctx) error
}

type DashboardController struct {
	dashboardUsecase usecase.DashboardUsecaseInterface
}

func NewDashboardController(dashboardUsecase usecase.DashboardUsecaseInterface) DashboardControllerInterface {
	return &DashboardController{
		dashboardUsecase: dashboardUsecase,
	}
}

func (dc *DashboardController) GetTransactions(c *fiber.Ctx) error {
	ctx := context.Background()

	query := request.GetAllTransactionsRequest{}
	if err := c.QueryParser(&query); err != nil {
		log.Errorf("[DashboardController] GetTransactions - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(query); err != nil {
		log.Errorf("[DashboardController] GetTransactions - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.Limit == 0 {
		query.Limit = 10
	}

	transactions, total, err := dc.dashboardUsecase.GetTransactions(ctx, query)
	if err != nil {
		log.Errorf("[DashboardController] GetTransactions - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get transactions",
		})
	}
	if len(transactions) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "No transactions found",
			"data":    []responsePkg.TransactionResponse{},
		})
	}

	// Convert to response
	var transactionResponses []responsePkg.TransactionResponse
	for _, transaction := range transactions {
		transactionResponse := responsePkg.TransactionResponse{
			ID:              transaction.ID,
			Name:            transaction.Name,
			Phone:           transaction.Phone,
			Email:           transaction.Email,
			Address:         transaction.Address,
			SubTotal:        transaction.SubTotal,
			TaxTotal:        transaction.TaxTotal,
			GrandTotal:      transaction.GrandTotal,
			MerchantID:      transaction.MerchantID,
			PaymentStatus:   transaction.PaymentStatus,
			PaymentMethod:   transaction.PaymentMethod,
			TransactionCode: transaction.TransactionCode,
			Notes:           transaction.Notes,
		}

		transactionResponses = append(transactionResponses, transactionResponse)
	}

	// Calculate pagination info
	paginationInfo := paginationPkg.CalculatePagination(query.Page, query.Limit, total)

	// Create final response
	responseData := responsePkg.GetAllTransactionsResponse{
		Transactions: transactionResponses,
		Pagination: responsePkg.PaginationResponse{
			CurrentPage:  paginationInfo.CurrentPage,
			TotalPages:   paginationInfo.TotalPages,
			TotalRecords: paginationInfo.TotalRecords,
			Limit:        paginationInfo.Limit,
			HasNext:      paginationInfo.HasNext,
			HasPrev:      paginationInfo.HasPrev,
		},
	}

	return c.JSON(fiber.Map{
		"message": "Transactions retrieved successfully",
		"data":    responseData,
	})
}

func (dc *DashboardController) GetTransactionByMerchants(c *fiber.Ctx) error {
	ctx := context.Background()

	query := request.GetAllTransactionsRequest{}
	if err := c.QueryParser(&query); err != nil {
		log.Errorf("[DashboardController] GetTransactionByMerchants - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(query); err != nil {
		log.Errorf("[DashboardController] GetTransactionByMerchants - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if query.Page == 0 {
		query.Page = 1
	}
	if query.Limit == 0 {
		query.Limit = 10
	}

	transactions, total, err := dc.dashboardUsecase.GetTransactionByMerchants(ctx, query)
	if err != nil {
		log.Errorf("[DashboardController] GetTransactionByMerchants - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get transactions by merchants",
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Transactions by merchants retrieved successfully",
		"data": fiber.Map{
			"transactions": transactions,
			"total":        total,
			"page":         query.Page,
			"limit":        query.Limit,
		},
	})
}

// GetManagerDashboard menampilkan dashboard untuk Manager (semua data)
func (dc *DashboardController) GetManagerDashboard(c *fiber.Ctx) error {
	ctx := context.Background()

	// Get user ID dan JWT token dari headers (akan di-set oleh API Gateway)
	userIDStr := c.Get("X-User-ID")
	if userIDStr == "" {
		log.Errorf("[DashboardController] GetManagerDashboard - 1: %v", "User ID not found in request headers")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "User ID not found in request headers",
		})
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		log.Errorf("[DashboardController] GetManagerDashboard - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Bad Request",
			"message": "Invalid user ID format",
		})
	}

	// Get JWT token from Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		log.Errorf("[DashboardController] GetManagerDashboard - 3: %v", "Authorization header required")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "Authorization header required",
		})
	}

	// Extract Bearer token
	jwtToken := strings.TrimPrefix(authHeader, "Bearer ")

	dashboard, err := dc.dashboardUsecase.GetManagerDashboard(ctx, uint(userID), jwtToken)
	if err != nil {
		if err == errors.ErrUnauthorized {
			log.Errorf("[DashboardController] GetManagerDashboard - 4: %v", "Access denied. Manager role required.")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Access denied. Manager role required.",
			})
		}

		log.Errorf("[DashboardController] GetManagerDashboard - 5: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Dashboard data retrieved successfully",
		"data":    dashboard,
	})
}

// GetKeeperDashboard menampilkan dashboard untuk Keeper (filtered by merchant)
func (dc *DashboardController) GetKeeperDashboard(c *fiber.Ctx) error {
	ctx := context.Background()

	// Get user ID dan JWT token dari headers (akan di-set oleh API Gateway)
	userIDStr := c.Get("X-User-ID")
	if userIDStr == "" {
		log.Errorf("[DashboardController] GetKeeperDashboard - 1: %v", "User ID not found in request headers")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "User ID not found in request headers",
		})
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		log.Errorf("[DashboardController] GetKeeperDashboard - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Bad Request",
			"message": "Invalid user ID format",
		})
	}

	// Get JWT token from Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		log.Errorf("[DashboardController] GetKeeperDashboard - 3: %v", "Authorization header required")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "Authorization header required",
		})
	}

	// Extract Bearer token
	jwtToken := strings.TrimPrefix(authHeader, "Bearer ")

	dashboard, err := dc.dashboardUsecase.GetKeeperDashboard(ctx, uint(userID), jwtToken)
	if err != nil {
		if err == errors.ErrUnauthorized {
			log.Errorf("[DashboardController] GetKeeperDashboard - 4: %v", "Access denied. Keeper role required.")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Access denied. Keeper role required.",
			})
		}

		log.Errorf("[DashboardController] GetKeeperDashboard - 5: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Dashboard data retrieved successfully",
		"data":    dashboard,
	})
}

// GetDashboardByMerchant menampilkan dashboard untuk merchant tertentu (untuk keeper)
func (dc *DashboardController) GetDashboardByMerchant(c *fiber.Ctx) error {
	ctx := context.Background()

	merchantIDStr := c.Params("merchant_id")
	merchantID, err := strconv.ParseUint(merchantIDStr, 10, 32)
	if err != nil {
		log.Errorf("[DashboardController] GetDashboardByMerchant - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Bad Request",
			"message": "Invalid merchant ID",
		})
	}

	// Get user ID dan JWT token dari headers (akan di-set oleh API Gateway)
	userIDStr := c.Get("X-User-ID")
	if userIDStr == "" {
		log.Errorf("[DashboardController] GetDashboardByMerchant - 2: %v", "User ID not found in request headers")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "User ID not found in request headers",
		})
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		log.Errorf("[DashboardController] GetDashboardByMerchant - 3: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Bad Request",
			"message": "Invalid user ID format",
		})
	}

	// Get JWT token from Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		log.Errorf("[DashboardController] GetDashboardByMerchant - 4: %v", "Authorization header required")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Unauthorized",
			"message": "Authorization header required",
		})
	}

	// Extract Bearer token
	jwtToken := strings.TrimPrefix(authHeader, "Bearer ")

	dashboard, err := dc.dashboardUsecase.GetDashboardByMerchant(ctx, uint(userID), uint(merchantID), jwtToken)
	if err != nil {
		if err == errors.ErrUnauthorized {
			log.Errorf("[DashboardController] GetDashboardByMerchant - 5: %v", "Access denied. You don't have permission to access this merchant.")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Access denied. You don't have permission to access this merchant.",
			})
		}

		log.Errorf("[DashboardController] GetDashboardByMerchant - 6: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Internal Server Error",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Dashboard data retrieved successfully",
		"data":    dashboard,
	})
}
