package repository

import (
	"context"
	"fmt"
	"strconv"
	"warehouse-project-go/transaction-service/controller/request"
	"warehouse-project-go/transaction-service/model"
	"warehouse-project-go/transaction-service/pkg/conv"
	"warehouse-project-go/transaction-service/pkg/pagination"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type TransactionRepositoryInterface interface {
	// Dashboard methods
	GetDashboardStats(ctx context.Context) (int64, int64, int64, error)
	GetDashboardStatsByMerchants(ctx context.Context, merchantIDs []uint) (int64, int64, int64, error)
	GetDashboardStatsByMerchant(ctx context.Context, merchantID uint) (int64, int64, int64, error)

	// Transaction methods
	GetTransactions(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error)
	GetTransactionByMerchants(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error)
	CreateTransactionWithProducts(ctx context.Context, transaction model.Transaction) (int64, error)

	// Midtrans related methods
	GetTransactionByOrderID(ctx context.Context, orderID string) (*model.Transaction, error)
	UpdatePaymentStatus(ctx context.Context, orderID string, paymentStatus, paymentMethod, transactionID, fraudStatus string) error
	GetTransactionByID(ctx context.Context, id uint) (*model.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

// CreateTransactionWithProducts implements TransactionRepositoryInterface with database transaction.
func (tr *transactionRepository) CreateTransactionWithProducts(ctx context.Context, transaction model.Transaction) (int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] CreateTransactionWithProducts - 1: %v", ctx.Err())
		return 0, ctx.Err()
	default:
		// Begin database transaction
		tx := tr.db.WithContext(ctx).Begin()
		if tx.Error != nil {
			log.Errorf("[TransactionRepository] CreateTransactionWithProducts - Begin transaction error: %v", tx.Error)
			return 0, tx.Error
		}

		// Defer rollback in case of error
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				log.Errorf("[TransactionRepository] CreateTransactionWithProducts - Panic recovered: %v", r)
			}
		}()

		// Store products temporarily
		products := transaction.TransactionProducts
		transaction.TransactionProducts = nil // Clear products to avoid GORM creating them

		if err := tx.Create(&transaction).Error; err != nil {
			tx.Rollback()
			log.Errorf("[TransactionRepository] CreateTransactionWithProducts - Create transaction error: %v", err)
			return 0, err
		}

		// Create transaction products manually
		for _, product := range products {
			modelTransactionProduct := model.TransactionProduct{
				ProductID:     product.ProductID,
				Quantity:      product.Quantity,
				Price:         product.Price,
				SubTotal:      product.SubTotal,
				TransactionID: transaction.ID,
			}

			if err := tx.Create(&modelTransactionProduct).Error; err != nil {
				tx.Rollback()
				log.Errorf("[TransactionRepository] CreateTransactionWithProducts - Create transaction product error: %v", err)
				return 0, err
			}
		}

		// Commit transaction
		if err := tx.Commit().Error; err != nil {
			log.Errorf("[TransactionRepository] CreateTransactionWithProducts - Commit error: %v", err)
			return 0, err
		}

		return int64(transaction.ID), nil
	}
}

// GetTransactionByMerchants implements TransactionRepositoryInterface.
func (tr *transactionRepository) GetTransactionByMerchants(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetTransactionByMerchants - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
		merchantID := conv.StringToUint(query.MerchantID)
		// Convert request to pagination params
		paginationParams := &pagination.PaginationParams{
			Page:       query.Page,
			Limit:      query.Limit,
			Search:     query.Search,
			SortBy:     query.SortBy,
			SortOrder:  query.SortOrder,
			MerchantID: merchantID,
		}

		// Validate and set defaults
		pagination.ValidateAndSetDefaults(paginationParams)

		// Validate sort fields
		allowedFields := pagination.GetAllowedSortFields()
		paginationParams.SortBy = pagination.ValidateSortBy(paginationParams.SortBy, allowedFields)
		paginationParams.SortOrder = pagination.ValidateSortOrder(paginationParams.SortOrder)

		// Calculate offset
		offset := pagination.GetOffset(paginationParams.Page, paginationParams.Limit)

		// Build query
		sql := tr.db.Model(&model.Transaction{})

		// Add search filter if provided
		if paginationParams.Search != "" {
			searchQuery := pagination.BuildSearchQuery(paginationParams.Search, []string{"name", "phone", "email"})
			sql = sql.Where("name ILIKE ? OR phone ILIKE ? OR email ILIKE ?", searchQuery, searchQuery, searchQuery)
		}

		// Add merchant filter if provided
		if paginationParams.MerchantID != 0 {
			sql = sql.Where("merchant_id = ?", paginationParams.MerchantID)
		}

		// Get total count
		var totalRecords int64
		if err := sql.Count(&totalRecords).Error; err != nil {
			log.Errorf("[TransactionRepository] GetTransactionByMerchants - Count error: %v", err)
			return nil, 0, err
		}

		// Get transactions with pagination
		var transactions []model.Transaction
		err := sql.WithContext(ctx).
			Preload("TransactionProducts").
			Select("id", "merchant_id", "grand_total", "payment_status", "name", "phone", "email", "created_at").
			Order(paginationParams.SortBy + " " + paginationParams.SortOrder).
			Offset(offset).
			Limit(paginationParams.Limit).
			Find(&transactions).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetTransactionByMerchants - 2: %v", err)
			return nil, 0, err
		}

		log.Infof("[TransactionRepository] GetTransactionByMerchants - Retrieved %d transactions, total: %d", len(transactions), totalRecords)
		return transactions, totalRecords, nil
	}
}

// GetTransactions implements TransactionRepositoryInterface.
func (tr *transactionRepository) GetTransactions(ctx context.Context, query request.GetAllTransactionsRequest) ([]model.Transaction, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetTransactions - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
		if query.Page <= 0 {
			query.Page = 1
		}
		if query.Limit <= 0 {
			query.Limit = 10
		}
		if query.SortBy == "" {
			query.SortBy = "created_at"
		}
		if query.SortOrder == "" {
			query.SortOrder = "desc"
		}

		// Calculate offset
		offset := (query.Page - 1) * query.Limit

		// Build query
		sql := tr.db.Model(&model.Transaction{})

		// Add search filter if provided
		if query.Search != "" {
			sql = sql.Where("name ILIKE ? OR phone ILIKE ?", "%"+query.Search+"%", "%"+query.Search+"%")
		}

		fmt.Println("Merchant ID", query.MerchantID)

		// Add merchant filter if provided
		if query.MerchantID != "" {
			merchantID, err := strconv.ParseUint(query.MerchantID, 10, 32)
			if err != nil {
				log.Errorf("[TransactionRepository] GetTransactions - Invalid merchant_id: %v", err)
				return nil, 0, err
			}
			sql = sql.Where("merchant_id = ?", uint(merchantID))
		}

		// Get total count
		var totalRecords int64

		if err := sql.Count(&totalRecords).Error; err != nil {
			log.Errorf("[GetAllTransactions - Count error] Failed to count transactions")
			return nil, 0, err
		}

		var transactions []model.Transaction
		err := sql.WithContext(ctx).
			Preload("TransactionProducts").
			Order(query.SortBy + " " + query.SortOrder).
			Offset(offset).
			Limit(query.Limit).
			Find(&transactions).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetTransactions - 2: %v", err)
			return nil, 0, err
		}
		return transactions, totalRecords, nil
	}
}

func NewTransactionRepository(db *gorm.DB) TransactionRepositoryInterface {
	return &transactionRepository{db: db}
}

// GetDashboardStats mengambil statistik dashboard untuk Manager (semua data)
func (tr *transactionRepository) GetDashboardStats(ctx context.Context) (int64, int64, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetDashboardStats - 1: %v", ctx.Err())
		return 0, 0, 0, ctx.Err()
	default:
		var totalRevenue int64
		var totalTransactions int64
		var productsSold int64

		// Get total revenue dan total transactions
		var result struct {
			TotalRevenue      int64 `json:"total_revenue"`
			TotalTransactions int64 `json:"total_transactions"`
		}

		err := tr.db.WithContext(ctx).Model(&model.Transaction{}).
			Where("payment_status = ?", model.PaymentStatusSuccess).
			Select("COALESCE(SUM(grand_total), 0) as total_revenue, COUNT(*) as total_transactions").
			Scan(&result).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetDashboardStats - 2: %v", err)
			return 0, 0, 0, err
		}

		totalRevenue = result.TotalRevenue
		totalTransactions = result.TotalTransactions

		// Get total products sold from successful transactions
		err = tr.db.WithContext(ctx).Model(&model.TransactionProduct{}).
			Joins("JOIN transactions ON transaction_products.transaction_id = transactions.id").
			Where("transactions.payment_status = ?", model.PaymentStatusSuccess).
			Select("COALESCE(SUM(transaction_products.quantity), 0) as products_sold").
			Scan(&productsSold).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetDashboardStats - 3: %v", err)
			return 0, 0, 0, err
		}

		return totalRevenue, totalTransactions, productsSold, nil
	}
}

// GetDashboardStatsByMerchants mengambil statistik dashboard untuk Keeper (filtered by merchant IDs)
func (tr *transactionRepository) GetDashboardStatsByMerchants(ctx context.Context, merchantIDs []uint) (int64, int64, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetDashboardStatsByMerchants - 1: %v", ctx.Err())
		return 0, 0, 0, ctx.Err()
	default:
		if len(merchantIDs) == 0 {
			return 0, 0, 0, nil
		}

		var totalRevenue int64
		var totalTransactions int64
		var productsSold int64

		// Get total revenue dan total transactions untuk merchants tertentu
		var result struct {
			TotalRevenue      int64 `json:"total_revenue"`
			TotalTransactions int64 `json:"total_transactions"`
		}

		err := tr.db.WithContext(ctx).Model(&model.Transaction{}).
			Where("merchant_id IN ? AND payment_status = ?", merchantIDs, model.PaymentStatusSuccess).
			Select("COALESCE(SUM(grand_total), 0) as total_revenue, COUNT(*) as total_transactions").
			Scan(&result).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetDashboardStatsByMerchants - 2: %v", err)
			return 0, 0, 0, err
		}

		totalRevenue = result.TotalRevenue
		totalTransactions = result.TotalTransactions

		// Get total products sold untuk merchants tertentu
		err = tr.db.WithContext(ctx).Model(&model.TransactionProduct{}).
			Joins("JOIN transactions ON transaction_products.transaction_id = transactions.id").
			Where("transactions.merchant_id IN ?", merchantIDs).
			Select("COALESCE(SUM(transaction_products.quantity), 0) as products_sold").
			Scan(&productsSold).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetDashboardStatsByMerchants - 3: %v", err)
			return 0, 0, 0, err
		}

		return totalRevenue, totalTransactions, productsSold, nil
	}
}

// GetDashboardStatsByMerchant mengambil statistik dashboard untuk merchant tertentu
func (tr *transactionRepository) GetDashboardStatsByMerchant(ctx context.Context, merchantID uint) (int64, int64, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetDashboardStatsByMerchant - 1: %v", ctx.Err())
		return 0, 0, 0, ctx.Err()
	default:
		var totalRevenue int64
		var totalTransactions int64
		var productsSold int64

		// Get total revenue dan total transactions untuk merchant tertentu
		var result struct {
			TotalRevenue      int64 `json:"total_revenue"`
			TotalTransactions int64 `json:"total_transactions"`
		}

		err := tr.db.WithContext(ctx).Model(&model.Transaction{}).
			Where("merchant_id = ? AND payment_status = ?", merchantID, model.PaymentStatusSuccess).
			Select("COALESCE(SUM(grand_total), 0) as total_revenue, COUNT(*) as total_transactions").
			Scan(&result).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetDashboardStatsByMerchant - 2: %v", err)
			return 0, 0, 0, err
		}

		totalRevenue = result.TotalRevenue
		totalTransactions = result.TotalTransactions

		// Get total products sold untuk merchant tertentu
		err = tr.db.WithContext(ctx).Model(&model.TransactionProduct{}).
			Joins("JOIN transactions ON transaction_products.transaction_id = transactions.id").
			Where("transactions.merchant_id = ?", merchantID).
			Select("COALESCE(SUM(transaction_products.quantity), 0) as products_sold").
			Scan(&productsSold).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetDashboardStatsByMerchant - 3: %v", err)
			return 0, 0, 0, err
		}

		return totalRevenue, totalTransactions, productsSold, nil
	}
}

// GetTransactionByOrderID mengambil transaksi berdasarkan OrderID
func (tr *transactionRepository) GetTransactionByOrderID(ctx context.Context, orderID string) (*model.Transaction, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetTransactionByOrderID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var transaction model.Transaction
		err := tr.db.WithContext(ctx).
			Preload("TransactionProducts").
			Where("order_id = ?", orderID).
			First(&transaction).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetTransactionByOrderID - 2: %v", err)
			return nil, err
		}

		return &transaction, nil
	}
}

// UpdatePaymentStatus mengupdate status pembayaran transaksi
func (tr *transactionRepository) UpdatePaymentStatus(ctx context.Context, orderID string, paymentStatus, paymentMethod, transactionID, fraudStatus string) error {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] UpdatePaymentStatus - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		updates := map[string]interface{}{
			"payment_status": paymentStatus,
		}

		if paymentMethod != "" {
			updates["payment_method"] = paymentMethod
		}
		if transactionID != "" {
			updates["transaction_code"] = transactionID
		}
		if fraudStatus != "" {
			updates["fraud_status"] = fraudStatus
		}

		err := tr.db.WithContext(ctx).
			Model(&model.Transaction{}).
			Where("order_id = ?", orderID).
			Updates(updates).Error

		if err != nil {
			log.Errorf("[TransactionRepository] UpdatePaymentStatus - 2: %v", err)
			return err
		}

		return nil
	}
}

// GetTransactionByID mengambil transaksi berdasarkan ID
func (tr *transactionRepository) GetTransactionByID(ctx context.Context, id uint) (*model.Transaction, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[TransactionRepository] GetTransactionByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var transaction model.Transaction
		err := tr.db.WithContext(ctx).
			Preload("TransactionProducts").
			Where("id = ?", id).
			First(&transaction).Error

		if err != nil {
			log.Errorf("[TransactionRepository] GetTransactionByID - 2: %v", err)
			return nil, err
		}

		return &transaction, nil
	}
}
