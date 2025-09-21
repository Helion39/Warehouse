package usecase

import (
	"context"
	"fmt"
	"time"
	"warehouse-project-go/transaction-service/controller/request"
	"warehouse-project-go/transaction-service/model"
	"warehouse-project-go/transaction-service/pkg/httpclient"
	"warehouse-project-go/transaction-service/pkg/rabbitmq"
	"warehouse-project-go/transaction-service/repository"

	"github.com/gofiber/fiber/v2/log"
)

type TransactionUsecaseInterface interface {
	CreateTransaction(ctx context.Context, transaction model.Transaction, jwtToken string) (int64, error)
	GetTransactionByOrderID(ctx context.Context, orderID string) (*model.Transaction, error)
	GetTransactions(ctx context.Context, query request.GetAllTransactionsRequest, jwtToken string) ([]model.Transaction, int64, error)
	UpdatePaymentStatus(ctx context.Context, orderID string, paymentStatus, paymentMethod, transactionID, fraudStatus string) error
}

type transactionUsecase struct {
	transactionRepository repository.TransactionRepositoryInterface
	merchantClient        httpclient.MerchantClientInterface
	productClient         httpclient.ProductClientInterface
	rabbitMQClient        *rabbitmq.RabbitMQClient
}

func NewTransactionUsecase(transactionRepository repository.TransactionRepositoryInterface, merchantClient httpclient.MerchantClientInterface, productClient httpclient.ProductClientInterface, rabbitMQClient *rabbitmq.RabbitMQClient) TransactionUsecaseInterface {
	return &transactionUsecase{
		transactionRepository: transactionRepository,
		merchantClient:        merchantClient,
		productClient:         productClient,
		rabbitMQClient:        rabbitMQClient,
	}
}

// CreateTransaction membuat transaksi baru dengan validasi stock
func (tu *transactionUsecase) CreateTransaction(ctx context.Context, transaction model.Transaction, jwtToken string) (int64, error) {
	// Validasi stock untuk setiap product sebelum membuat transaksi
	if err := tu.validateProductStocks(ctx, transaction, jwtToken); err != nil {
		log.Errorf("[TransactionUsecase] CreateTransaction - Stock validation failed: %v", err)
		return 0, err
	}

	log.Infof("[TransactionUsecase] CreateTransaction - Stock validation passed for transaction with %d products", len(transaction.TransactionProducts))

	// Create transaction in database
	transactionID, err := tu.transactionRepository.CreateTransactionWithProducts(ctx, transaction)
	if err != nil {
		log.Errorf("[TransactionUsecase] CreateTransaction - Failed to create transaction: %v", err)
		return 0, err
	}

	// Publish stock reduced event asynchronously
	go func() {
		if err := tu.publishStockReducedEvent(ctx, transaction); err != nil {
			log.Errorf("[TransactionUsecase] CreateTransaction - Failed to publish stock reduced event: %v", err)
		}
	}()

	return transactionID, nil
}

// validateProductStocks memvalidasi stock untuk setiap product dalam transaksi
func (tu *transactionUsecase) validateProductStocks(ctx context.Context, transaction model.Transaction, jwtToken string) error {

	for _, product := range transaction.TransactionProducts {
		// Get stock information from merchant service
		merchantProduct, err := tu.merchantClient.GetMerchantProductStock(
			ctx,
			transaction.MerchantID,
			product.ProductID,
			jwtToken,
		)
		if err != nil {
			log.Errorf("[TransactionUsecase] validateProductStocks - 3: %v", err)
			return err
		}

		// Check if available stock is sufficient
		if merchantProduct.Stock < int(product.Quantity) {
			log.Errorf("[TransactionUsecase] validateProductStocks - Insufficient stock for product %d. Required: %d, Available: %d",
				product.ProductID, product.Quantity, merchantProduct.Stock)
			return fmt.Errorf("stock tidak mencukupi untuk product '%s'. Dibutuhkan: %d, Tersedia: %d",
				merchantProduct.ProductName, product.Quantity, merchantProduct.Stock)
		}

		log.Infof("[TransactionUsecase] validateProductStocks - Stock validation passed for product %d (%s). Required: %d, Available: %d",
			product.ProductID, merchantProduct.ProductName, product.Quantity, merchantProduct.Stock)
	}

	return nil
}

// publishStockReducedEvent publishes stock reduced event to RabbitMQ
func (tu *transactionUsecase) publishStockReducedEvent(ctx context.Context, transaction model.Transaction) error {
	// Prepare products for event
	var products []rabbitmq.StockReducedProduct
	for _, product := range transaction.TransactionProducts {
		products = append(products, rabbitmq.StockReducedProduct{
			ProductID: product.ProductID,
			Quantity:  product.Quantity,
		})
	}

	// Create event
	event := rabbitmq.StockReducedEvent{
		MerchantID: transaction.MerchantID,
		Products:   products,
		OrderID:    transaction.OrderID,
		Timestamp:  time.Now(),
	}

	// Publish event
	return tu.rabbitMQClient.PublishStockReducedEvent(ctx, event)
}

// GetTransactionByOrderID mengambil transaksi berdasarkan OrderID
func (tu *transactionUsecase) GetTransactionByOrderID(ctx context.Context, orderID string) (*model.Transaction, error) {
	return tu.transactionRepository.GetTransactionByOrderID(ctx, orderID)
}

// GetTransactions mengambil semua transaksi dengan data product yang lengkap
func (tu *transactionUsecase) GetTransactions(ctx context.Context, query request.GetAllTransactionsRequest, jwtToken string) ([]model.Transaction, int64, error) {
	// Get transactions from repository
	transactions, total, err := tu.transactionRepository.GetTransactions(ctx, query)
	if err != nil {
		log.Errorf("[TransactionUsecase] GetTransactions - Failed to get transactions: %v", err)
		return nil, 0, err
	}

	// Enrich transactions with product and merchant data
	for i := range transactions {
		if err := tu.enrichTransactionWithProductData(ctx, &transactions[i], jwtToken); err != nil {
			log.Warnf("[TransactionUsecase] GetTransactions - Failed to enrich transaction %d with product data: %v", transactions[i].ID, err)
			// Continue with other transactions even if one fails
		}

		if err := tu.enrichTransactionWithMerchantData(ctx, &transactions[i], jwtToken); err != nil {
			log.Warnf("[TransactionUsecase] GetTransactions - Failed to enrich transaction %d with merchant data: %v", transactions[i].ID, err)
			// Continue with other transactions even if one fails
		}
	}

	return transactions, total, nil
}

// enrichTransactionWithProductData menambahkan data product yang lengkap ke transaction
func (tu *transactionUsecase) enrichTransactionWithProductData(ctx context.Context, transaction *model.Transaction, jwtToken string) error {
	// Collect all product IDs from transaction products
	var productIDs []uint
	for _, tp := range transaction.TransactionProducts {
		productIDs = append(productIDs, tp.ProductID)
	}

	if len(productIDs) == 0 {
		return nil
	}

	// Get products data from product service
	products, err := tu.productClient.GetProductsByIDs(ctx, productIDs, jwtToken)
	if err != nil {
		log.Errorf("[TransactionUsecase] enrichTransactionWithProductData - Failed to get products: %v", err)
		return err
	}

	// Create a map for quick lookup
	productMap := make(map[uint]httpclient.ProductResponse)
	for _, product := range products {
		productMap[product.ID] = product
	}

	// Update transaction products with product data
	for i := range transaction.TransactionProducts {
		tp := &transaction.TransactionProducts[i]
		if product, exists := productMap[tp.ProductID]; exists {
			tp.ProductName = product.Name
			tp.ProductPhoto = product.Thumbnail
			tp.ProductAbout = product.About
			tp.ProductCategoryID = product.Category.ID
			tp.ProductCategoryName = product.Category.Name
			tp.ProductCategoryPhoto = product.Category.Photo
		}
	}

	return nil
}

// enrichTransactionWithMerchantData menambahkan data merchant ke transaction
func (tu *transactionUsecase) enrichTransactionWithMerchantData(ctx context.Context, transaction *model.Transaction, jwtToken string) error {
	// Get merchant data from merchant service
	merchant, err := tu.merchantClient.GetMerchantByID(ctx, transaction.MerchantID, jwtToken)
	if err != nil {
		log.Errorf("[TransactionUsecase] enrichTransactionWithMerchantData - Failed to get merchant %d: %v", transaction.MerchantID, err)
		return err
	}

	// Update transaction with merchant data
	transaction.MerchantName = merchant.Name

	return nil
}

// UpdatePaymentStatus mengupdate status pembayaran transaksi
func (tu *transactionUsecase) UpdatePaymentStatus(ctx context.Context, orderID string, paymentStatus, paymentMethod, transactionID, fraudStatus string) error {
	return tu.transactionRepository.UpdatePaymentStatus(ctx, orderID, paymentStatus, paymentMethod, transactionID, fraudStatus)
}
