package usecase

import (
	"context"
	"strconv"
	"warehouse-project-go/transaction-service/controller/request"
	"warehouse-project-go/transaction-service/controller/response"
	"warehouse-project-go/transaction-service/model"
	"warehouse-project-go/transaction-service/pkg/errors"
	"warehouse-project-go/transaction-service/pkg/httpclient"
	"warehouse-project-go/transaction-service/repository"

	"github.com/gofiber/fiber/v2/log"
)

type DashboardUsecaseInterface interface {
	GetManagerDashboard(ctx context.Context, userID uint, jwtToken string) (*response.ManagerDashboardResponse, error)
	GetKeeperDashboard(ctx context.Context, userID uint, jwtToken string) (*response.KeeperDashboardResponse, error)
	GetDashboardByMerchant(ctx context.Context, userID uint, merchantID uint, jwtToken string) (*response.DashboardByMerchantResponse, error)

	// Transaction methods
	GetTransactions(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error)
	GetTransactionByMerchants(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error)
}

type dashboardUsecase struct {
	transactionRepository repository.TransactionRepositoryInterface
	merchantClient        httpclient.MerchantClientInterface
	userClient            httpclient.UserClientInterface
}

// GetTransactionByMerchants implements DashboardUsecaseInterface.
func (du *dashboardUsecase) GetTransactionByMerchants(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error) {
	return du.transactionRepository.GetTransactionByMerchants(ctx, query)
}

// GetTransactions implements DashboardUsecaseInterface.
func (du *dashboardUsecase) GetTransactions(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error) {
	// Convert MerchantID from string to uint if provided
	if query.MerchantID != "" {
		merchantID, err := strconv.ParseUint(query.MerchantID, 10, 32)
		if err != nil {
			log.Errorf("[DashboardUsecase] GetTransactions - Invalid merchant_id: %v", err)
			return nil, 0, errors.ErrBadRequest
		}
		// Create a new query with converted MerchantID
		convertedQuery := query
		convertedQuery.MerchantID = strconv.FormatUint(merchantID, 10)
		return du.transactionRepository.GetTransactions(ctx, convertedQuery)
	}
	return du.transactionRepository.GetTransactions(ctx, query)
}

func NewDashboardUsecase(
	transactionRepository repository.TransactionRepositoryInterface,
	merchantClient httpclient.MerchantClientInterface,
	userClient httpclient.UserClientInterface,
) DashboardUsecaseInterface {
	return &dashboardUsecase{
		transactionRepository: transactionRepository,
		merchantClient:        merchantClient,
		userClient:            userClient,
	}
}

// GetManagerDashboard mengambil data dashboard untuk Manager (semua data)
func (du *dashboardUsecase) GetManagerDashboard(ctx context.Context, userID uint, jwtToken string) (*response.ManagerDashboardResponse, error) {
	// Verifikasi user adalah Manager
	user, err := du.userClient.GetUserByID(ctx, userID, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetManagerDashboard - 1: %v", err)
		return nil, err
	}

	// Check if user has Manager role
	isManager := false
	if user.RoleName == "Manager" {
		isManager = true
	}

	if !isManager {
		log.Errorf("[DashboardUsecase] GetManagerDashboard - 2: %v", "Access denied. Manager role required.")
		return nil, errors.ErrUnauthorized
	}

	// Get all transaction data
	totalRevenue, totalTransactions, productsSold, err := du.transactionRepository.GetDashboardStats(ctx)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetManagerDashboard - 3: %v", err)
		return nil, err
	}

	// Get additional stats for manager
	totalMerchants, totalKeepers, err := du.merchantClient.GetManagerStats(ctx, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetManagerDashboard - 4: %v", err)
		return nil, err
	}

	return &response.ManagerDashboardResponse{
		DashboardResponse: response.DashboardResponse{
			TotalRevenue:      totalRevenue,
			TotalTransactions: totalTransactions,
			ProductsSold:      productsSold,
		},
		TotalMerchants: totalMerchants,
		TotalKeepers:   totalKeepers,
	}, nil
}

// GetKeeperDashboard mengambil data dashboard untuk Keeper (filtered by assigned merchants)
func (du *dashboardUsecase) GetKeeperDashboard(ctx context.Context, userID uint, jwtToken string) (*response.KeeperDashboardResponse, error) {
	// Verifikasi user adalah Keeper
	user, err := du.userClient.GetUserByID(ctx, userID, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetKeeperDashboard - 1: %v", err)
		return nil, err
	}

	// Check if user has Keeper role
	isKeeper := false
	if user.RoleName == "Keeper" {
		isKeeper = true
	}

	if !isKeeper {
		log.Errorf("[DashboardUsecase] GetKeeperDashboard - 2: %v", "Access denied. Keeper role required.")
		return nil, errors.ErrUnauthorized
	}

	// Get merchants assigned to this keeper
	merchants, err := du.merchantClient.GetMerchantsByKeeperID(ctx, userID, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetKeeperDashboard - 2: %v", err)
		return nil, err
	}

	// Get merchant IDs
	var merchantIDs []uint
	for _, merchant := range merchants {
		merchantIDs = append(merchantIDs, merchant.ID)
	}

	// Get dashboard stats for assigned merchants
	totalRevenue, totalTransactions, productsSold, err := du.transactionRepository.GetDashboardStatsByMerchants(ctx, merchantIDs)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetKeeperDashboard - 3: %v", err)
		return nil, err
	}

	// Get detailed stats per merchant
	var merchantSummaries []response.MerchantSummary
	for _, merchant := range merchants {
		merchantRevenue, merchantTransactions, merchantProducts, err := du.transactionRepository.GetDashboardStatsByMerchant(ctx, merchant.ID)
		if err != nil {
			log.Errorf("[DashboardUsecase] GetKeeperDashboard - 4: %v", err)
			continue // Skip if error, continue with other merchants
		}

		// Get merchant products
		products, err := du.merchantClient.GetMerchantProducts(ctx, merchant.ID, jwtToken)
		if err != nil {
			log.Errorf("[DashboardUsecase] GetKeeperDashboard - 5: %v", err)
			// Continue without products if error
		}

		// Convert to response format
		var responseProducts []response.MerchantProduct
		for _, product := range products {
			responseProducts = append(responseProducts, response.MerchantProduct{
				ID:                   product.ID,
				MerchantID:           product.MerchantID,
				ProductID:            product.ProductID,
				ProductName:          product.ProductName,
				ProductAbout:         product.ProductAbout,
				ProductPhoto:         product.ProductPhoto,
				ProductPrice:         product.ProductPrice,
				ProductCategory:      product.ProductCategory,
				ProductCategoryPhoto: product.ProductCategoryPhoto,
				Stock:                product.Stock,
				WarehouseID:          product.WarehouseID,
				WarehouseName:        product.WarehouseName,
				WarehousePhoto:       product.WarehousePhoto,
				WarehousePhone:       product.WarehousePhone,
			})
		}

		merchantSummaries = append(merchantSummaries, response.MerchantSummary{
			ID:                merchant.ID,
			Name:              merchant.Name,
			TotalRevenue:      merchantRevenue,
			TotalTransactions: merchantTransactions,
			ProductsSold:      merchantProducts,
			Products:          responseProducts,
		})
	}

	return &response.KeeperDashboardResponse{
		DashboardResponse: response.DashboardResponse{
			TotalRevenue:      totalRevenue,
			TotalTransactions: totalTransactions,
			ProductsSold:      productsSold,
		},
		AssignedMerchants: merchantSummaries,
	}, nil
}

// GetDashboardByMerchant mengambil data dashboard untuk merchant tertentu
func (du *dashboardUsecase) GetDashboardByMerchant(ctx context.Context, userID uint, merchantID uint, jwtToken string) (*response.DashboardByMerchantResponse, error) {
	// Verifikasi user adalah Keeper dan memiliki akses ke merchant ini
	user, err := du.userClient.GetUserByID(ctx, userID, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetDashboardByMerchant - 1: %v", err)
		return nil, err
	}

	// Check if user has Keeper role
	isKeeper := false
	if user.RoleName == "Keeper" {
		isKeeper = true
	}

	if !isKeeper {
		log.Errorf("[DashboardUsecase] GetDashboardByMerchant - 2: %v", "Access denied. Keeper role required.")
		return nil, errors.ErrUnauthorized
	}

	// Verify keeper has access to this merchant
	merchant, err := du.merchantClient.GetMerchantByID(ctx, merchantID, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetDashboardByMerchant - 3: %v", err)
		return nil, err
	}

	if merchant.KeeperID != userID {
		log.Errorf("[DashboardUsecase] GetDashboardByMerchant - 4: %v", "Access denied. You don't have permission to access this merchant.")
		return nil, errors.ErrUnauthorized
	}

	// Get dashboard stats for specific merchant
	totalRevenue, totalTransactions, productsSold, err := du.transactionRepository.GetDashboardStatsByMerchant(ctx, merchantID)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetDashboardByMerchant - 5: %v", err)
		return nil, err
	}

	// Get merchant products
	products, err := du.merchantClient.GetMerchantProducts(ctx, merchantID, jwtToken)
	if err != nil {
		log.Errorf("[DashboardUsecase] GetDashboardByMerchant - 6: %v", err)
		// Continue without products if error
	}

	// Convert to response format
	var responseProducts []response.MerchantProduct
	for _, product := range products {
		responseProducts = append(responseProducts, response.MerchantProduct{
			ID:                   product.ID,
			MerchantID:           product.MerchantID,
			ProductID:            product.ProductID,
			ProductName:          product.ProductName,
			ProductAbout:         product.ProductAbout,
			ProductPhoto:         product.ProductPhoto,
			ProductPrice:         product.ProductPrice,
			ProductCategory:      product.ProductCategory,
			ProductCategoryPhoto: product.ProductCategoryPhoto,
			Stock:                product.Stock,
			WarehouseID:          product.WarehouseID,
			WarehouseName:        product.WarehouseName,
			WarehousePhoto:       product.WarehousePhoto,
			WarehousePhone:       product.WarehousePhone,
		})
	}

	// Create merchant summary with products
	merchantSummary := response.MerchantSummary{
		ID:                merchant.ID,
		Name:              merchant.Name,
		TotalRevenue:      totalRevenue,
		TotalTransactions: totalTransactions,
		ProductsSold:      productsSold,
		Products:          responseProducts,
	}

	return &response.DashboardByMerchantResponse{
		DashboardResponse: response.DashboardResponse{
			TotalRevenue:      totalRevenue,
			TotalTransactions: totalTransactions,
			ProductsSold:      productsSold,
		},
		Merchant: merchantSummary,
	}, nil
}
