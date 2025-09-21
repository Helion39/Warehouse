package usecase

import (
	"context"
	"fmt"
	"time"
	"warehouse-project-go/merchant-service/model"
	"warehouse-project-go/merchant-service/pkg/httpclient"
	"warehouse-project-go/merchant-service/pkg/pagination"
	"warehouse-project-go/merchant-service/pkg/rabbitmq"
	"warehouse-project-go/merchant-service/repository"

	"github.com/gofiber/fiber/v2/log"
)

type MerchantProductUsecaseInterface interface {
	CreateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error
	GetMerchantProductByID(ctx context.Context, id uint) (*model.MerchantProduct, *httpclient.ProductResponse, *httpclient.WarehouseResponse, error)
	GetMerchantProducts(ctx context.Context, params pagination.PaginationParams) ([]model.MerchantProduct, []httpclient.ProductResponse, []httpclient.WarehouseResponse, int64, error)
	GetMerchantProductByBarcode(ctx context.Context, barcode string, merchantID uint) (*model.MerchantProduct, *httpclient.ProductResponse, *httpclient.WarehouseResponse, error)
	UpdateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error
	DeleteMerchantProduct(ctx context.Context, id uint) error
	DeleteAllProductMerchantProducts(ctx context.Context, productID uint) error

	GetProductTotalStock(ctx context.Context, productID uint) (int, error)
}

type merchantProductUsecase struct {
	merchantProductRepository repository.MerchantProductRepositoryInterface
	productClient             httpclient.ProductClientInterface
	warehouseClient           httpclient.WarehouseClientInterface
	rabbitMQService           *rabbitmq.RabbitMQService
}

// CreateMerchantProduct implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) CreateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error {
	// 1. Validasi stock warehouse sebelum membuat merchant product
	warehouseProductStock, err := m.warehouseClient.GetWarehouseProductStock(ctx, merchantProduct.WarehouseID, merchantProduct.ProductID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] CreateMerchantProduct - Failed to get warehouse product stock: %v", err)
		return err
	}

	// 2. Cek apakah stock yang diinput tidak melebihi stock yang tersedia di warehouse
	if merchantProduct.Stock > warehouseProductStock.Stock {
		log.Errorf("[MerchantProductUsecase] CreateMerchantProduct - Stock input (%d) exceeds available warehouse stock (%d)", merchantProduct.Stock, warehouseProductStock.Stock)
		return fmt.Errorf("stock yang diinput (%d) melebihi stock yang tersedia di warehouse (%d)", merchantProduct.Stock, warehouseProductStock.Stock)
	}

	log.Infof("[MerchantProductUsecase] CreateMerchantProduct - Stock validation passed. Input: %d, Available: %d", merchantProduct.Stock, warehouseProductStock.Stock)

	// 3. Buat merchant product di database
	if err := m.merchantProductRepository.CreateMerchantProduct(ctx, merchantProduct); err != nil {
		log.Errorf("[MerchantProductUsecase] CreateMerchantProduct - Failed to create merchant product: %v", err)
		return err
	}

	// 4. Publish event untuk mengurangi stock di warehouse (asynchronous)
	stockReductionEvent := rabbitmq.StockReductionEvent{
		WarehouseID: merchantProduct.WarehouseID,
		ProductID:   merchantProduct.ProductID,
		Stock:       merchantProduct.Stock,
		MerchantID:  merchantProduct.MerchantID,
		Timestamp:   time.Now(),
	}

	if err := m.rabbitMQService.PublishStockReductionEvent(ctx, stockReductionEvent); err != nil {
		log.Errorf("[MerchantProductUsecase] CreateMerchantProduct - Failed to publish stock reduction event: %v", err)
		// Note: Tidak rollback merchant product karena event bisa di-retry
		// Warehouse service akan handle stock reduction secara asynchronous
	} else {
		log.Infof("[MerchantProductUsecase] CreateMerchantProduct - Successfully published stock reduction event for merchant product %d", merchantProduct.ID)
	}

	return nil
}

// DeleteMerchantProduct implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) DeleteMerchantProduct(ctx context.Context, id uint) error {
	return m.merchantProductRepository.DeleteMerchantProduct(ctx, id)
}

// DeleteAllProductMerchantProducts implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) DeleteAllProductMerchantProducts(ctx context.Context, productID uint) error {
	log.Infof("[MerchantProductUsecase] Deleting all merchant products for product %d", productID)

	err := m.merchantProductRepository.DeleteAllProductMerchantProducts(ctx, productID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] DeleteAllProductMerchantProducts - Failed to delete merchant products for product %d: %v", productID, err)
		return err
	}

	log.Infof("[MerchantProductUsecase] Successfully deleted all merchant products for product %d", productID)
	return nil
}

// GetMerchantProductByID implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) GetMerchantProductByID(ctx context.Context, id uint) (*model.MerchantProduct, *httpclient.ProductResponse, *httpclient.WarehouseResponse, error) {
	merchantProduct, err := m.merchantProductRepository.GetMerchantProductByID(ctx, id)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProductByID - 1: %v", err)
		return nil, nil, nil, err
	}

	product, err := m.productClient.GetProductByID(ctx, merchantProduct.ProductID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProductByID - 2: %v", err)
		return nil, nil, nil, err
	}

	warehouse, err := m.warehouseClient.GetWarehouseByID(ctx, merchantProduct.WarehouseID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProductByID - 3: %v", err)
		return nil, nil, nil, err
	}

	return merchantProduct, product, warehouse, nil
}

// GetMerchantProductByBarcode implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) GetMerchantProductByBarcode(ctx context.Context, barcode string, merchantID uint) (*model.MerchantProduct, *httpclient.ProductResponse, *httpclient.WarehouseResponse, error) {
	// 1. Ambil data product berdasarkan barcode dari product-service
	product, err := m.productClient.GetProductByBarcode(ctx, barcode)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProductByBarcode - 1: %v", err)
		return nil, nil, nil, err
	}

	// 2. Cari merchant product berdasarkan product ID dan merchant ID
	merchantProduct, err := m.merchantProductRepository.GetMerchantProductByProductIDAndMerchantID(ctx, product.ID, merchantID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProductByBarcode - 2: %v", err)
		return nil, nil, nil, fmt.Errorf("merchant product not found for product %d and merchant %d", product.ID, merchantID)
	}

	// 3. Ambil data warehouse
	warehouse, err := m.warehouseClient.GetWarehouseByID(ctx, merchantProduct.WarehouseID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProductByBarcode - 3: %v", err)
		return nil, nil, nil, err
	}

	log.Infof("[MerchantProductUsecase] GetMerchantProductByBarcode - Successfully retrieved merchant product for barcode %s, merchant %d", barcode, merchantID)
	return merchantProduct, product, warehouse, nil
}

// GetMerchantProducts implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) GetMerchantProducts(ctx context.Context, params pagination.PaginationParams) ([]model.MerchantProduct, []httpclient.ProductResponse, []httpclient.WarehouseResponse, int64, error) {
	merchantProducts, totalRecords, err := m.merchantProductRepository.GetMerchantProducts(ctx, params)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetMerchantProducts - 1: %v", err)
		return nil, nil, nil, 0, err
	}

	var products []httpclient.ProductResponse
	var warehouses []httpclient.WarehouseResponse

	// Jika ada merchant products, ambil data product dan warehouse dari service
	if len(merchantProducts) > 0 {
		var productIDs []uint
		var warehouseIDs []uint
		for _, mp := range merchantProducts {
			productIDs = append(productIDs, mp.ProductID)
			warehouseIDs = append(warehouseIDs, mp.WarehouseID)
		}

		log.Infof("[MerchantProductUsecase] GetMerchantProducts - Getting %d products and %d warehouses for merchant products", len(productIDs), len(warehouseIDs))

		// Ambil data products dari product-service
		products, err = m.productClient.GetProductsByIDs(ctx, productIDs)
		if err != nil {
			// Log error tapi jangan return error, karena merchant product data sudah valid
			log.Warnf("[MerchantProductUsecase] GetMerchantProducts - Failed to get products: %v", err)
		} else {
			log.Infof("[MerchantProductUsecase] GetMerchantProducts - Successfully retrieved %d products", len(products))
		}

		// Ambil data warehouses dari warehouse-service
		warehouses, err = m.warehouseClient.GetWarehousesByIDs(ctx, warehouseIDs)
		if err != nil {
			// Log error tapi jangan return error, karena merchant product data sudah valid
			log.Warnf("[MerchantProductUsecase] GetMerchantProducts - Failed to get warehouses: %v", err)
		} else {
			log.Infof("[MerchantProductUsecase] GetMerchantProducts - Successfully retrieved %d warehouses", len(warehouses))
		}
	} else {
		log.Infof("[MerchantProductUsecase] GetMerchantProducts - No merchant products found")
	}

	return merchantProducts, products, warehouses, totalRecords, nil
}

// UpdateMerchantProduct implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) UpdateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error {
	// Validasi stock warehouse sebelum mengupdate merchant product
	warehouseProductStock, err := m.warehouseClient.GetWarehouseProductStock(ctx, merchantProduct.WarehouseID, merchantProduct.ProductID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] UpdateMerchantProduct - Failed to get warehouse product stock: %v", err)
		return err
	}

	// Cek apakah stock yang diinput tidak melebihi stock yang tersedia di warehouse
	if merchantProduct.Stock > warehouseProductStock.Stock {
		log.Errorf("[MerchantProductUsecase] UpdateMerchantProduct - Stock input (%d) exceeds available warehouse stock (%d)", merchantProduct.Stock, warehouseProductStock.Stock)
		return fmt.Errorf("stock yang diinput (%d) melebihi stock yang tersedia di warehouse (%d)", merchantProduct.Stock, warehouseProductStock.Stock)
	}

	log.Infof("[MerchantProductUsecase] UpdateMerchantProduct - Stock validation passed. Input: %d, Available: %d", merchantProduct.Stock, warehouseProductStock.Stock)

	return m.merchantProductRepository.UpdateMerchantProduct(ctx, merchantProduct)
}

// GetProductTotalStock implements MerchantProductUsecaseInterface.
func (m *merchantProductUsecase) GetProductTotalStock(ctx context.Context, productID uint) (int, error) {
	totalStock, err := m.merchantProductRepository.GetProductTotalStock(ctx, productID)
	if err != nil {
		log.Errorf("[MerchantProductUsecase] GetProductTotalStock - Failed to get total stock for product %d: %v", productID, err)
		return 0, err
	}

	log.Infof("[MerchantProductUsecase] GetProductTotalStock - Successfully retrieved total stock for product %d: %d", productID, totalStock)
	return totalStock, nil
}

func NewMerchantProductUsecase(merchantProductRepository repository.MerchantProductRepositoryInterface, productClient httpclient.ProductClientInterface, warehouseClient httpclient.WarehouseClientInterface, rabbitMQService *rabbitmq.RabbitMQService) MerchantProductUsecaseInterface {
	return &merchantProductUsecase{
		merchantProductRepository: merchantProductRepository,
		productClient:             productClient,
		warehouseClient:           warehouseClient,
		rabbitMQService:           rabbitMQService,
	}
}
