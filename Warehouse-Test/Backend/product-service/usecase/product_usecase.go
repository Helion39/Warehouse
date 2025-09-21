package usecase

import (
	"context"
	"warehouse-project-go/product-service/model"
	"warehouse-project-go/product-service/pkg/errors"
	"warehouse-project-go/product-service/pkg/httpclient"
	"warehouse-project-go/product-service/repository"

	"github.com/rs/zerolog/log"
)

type ProductUsecaseInterface interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	GetAllProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Product, int64, error)
	GetProductByID(ctx context.Context, id uint) (*model.Product, error)
	GetProductByBarcode(ctx context.Context, barcode string) (*model.Product, error)
	UpdateProduct(ctx context.Context, product *model.Product) error
	DeleteProduct(ctx context.Context, id uint) error
}

type productUsecase struct {
	productRepo     repository.ProductRepositoryInterface
	warehouseClient *httpclient.WarehouseClient
	merchantClient  *httpclient.MerchantClient
}

// CreateProduct implements ProductUsecaseInterface.
func (p *productUsecase) CreateProduct(ctx context.Context, product *model.Product) error {
	return p.productRepo.CreateProduct(ctx, product)
}

// DeleteProduct implements ProductUsecaseInterface.
func (p *productUsecase) DeleteProduct(ctx context.Context, id uint) error {
	// 1. Check warehouse stock
	warehouseStock, err := p.warehouseClient.GetProductStockAcrossWarehouses(ctx, id)
	if err != nil {
		log.Error().Err(err).Msgf("[DeleteProduct] Failed to check warehouse stock for product %d", id)
		return &errors.WarehouseServiceError{
			ProductID: id,
			Message:   err.Error(),
		}
	}

	// 2. Check merchant stock
	merchantStock, err := p.merchantClient.GetProductStockAcrossMerchants(ctx, id)
	if err != nil {
		log.Error().Err(err).Msgf("[DeleteProduct] Failed to check merchant stock for product %d", id)
		return &errors.MerchantServiceError{
			ProductID: id,
			Message:   err.Error(),
		}
	}

	// 3. Validate deletion
	if warehouseStock > 0 || merchantStock > 0 {
		log.Warn().Msgf("[DeleteProduct] Cannot delete product %d: warehouse stock=%d, merchant stock=%d",
			id, warehouseStock, merchantStock)
		return &errors.ProductHasStockError{
			ProductID:      id,
			WarehouseStock: warehouseStock,
			MerchantStock:  merchantStock,
		}
	}

	log.Info().Msgf("[DeleteProduct] Product %d can be safely deleted. Warehouse stock=%d, merchant stock=%d",
		id, warehouseStock, merchantStock)

	// 4. Cascade delete: merchant_products → warehouse_products → products
	log.Info().Msgf("[DeleteProduct] Starting cascade delete for product %d", id)

	// 4a. Delete all merchant_products for this product
	if err := p.merchantClient.DeleteAllProductMerchantProducts(ctx, id); err != nil {
		log.Error().Err(err).Msgf("[DeleteProduct] Failed to delete merchant products for product %d", id)
		return &errors.MerchantServiceError{
			ProductID: id,
			Message:   err.Error(),
		}
	}
	log.Info().Msgf("[DeleteProduct] Successfully deleted all merchant products for product %d", id)

	// 4b. Delete all warehouse_products for this product
	if err := p.warehouseClient.DeleteAllProductWarehouseProducts(ctx, id); err != nil {
		log.Error().Err(err).Msgf("[DeleteProduct] Failed to delete warehouse products for product %d", id)
		return &errors.WarehouseServiceError{
			ProductID: id,
			Message:   err.Error(),
		}
	}
	log.Info().Msgf("[DeleteProduct] Successfully deleted all warehouse products for product %d", id)

	// 4c. Delete the product itself
	if err := p.productRepo.DeleteProduct(ctx, id); err != nil {
		log.Error().Err(err).Msgf("[DeleteProduct] Failed to delete product %d", id)
		return err
	}

	log.Info().Msgf("[DeleteProduct] Successfully completed cascade delete for product %d", id)
	return nil
}

// GetAllProducts implements ProductUsecaseInterface.
func (p *productUsecase) GetAllProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Product, int64, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get products from repository
	products, totalRecords, err := p.productRepo.GetAllProducts(ctx, page, limit, search, sortBy, sortOrder)
	if err != nil {
		log.Error().Err(err).Msg("[GetAllProducts - 1] Failed to get all products")
		return nil, 0, err
	}

	return products, totalRecords, nil
}

// GetProductByID implements ProductUsecaseInterface.
func (p *productUsecase) GetProductByID(ctx context.Context, id uint) (*model.Product, error) {
	return p.productRepo.GetProductByID(ctx, id)
}

// GetProductByBarcode implements ProductUsecaseInterface.
func (p *productUsecase) GetProductByBarcode(ctx context.Context, barcode string) (*model.Product, error) {
	return p.productRepo.GetProductByBarcode(ctx, barcode)
}

// UpdateProduct implements ProductUsecaseInterface.
func (p *productUsecase) UpdateProduct(ctx context.Context, product *model.Product) error {
	return p.productRepo.UpdateProduct(ctx, product)
}

func NewProductUsecase(productRepo repository.ProductRepositoryInterface, warehouseClient *httpclient.WarehouseClient, merchantClient *httpclient.MerchantClient) ProductUsecaseInterface {
	return &productUsecase{
		productRepo:     productRepo,
		warehouseClient: warehouseClient,
		merchantClient:  merchantClient,
	}
}
