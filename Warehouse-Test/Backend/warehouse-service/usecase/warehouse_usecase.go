package usecase

import (
	"context"
	"warehouse-project-go/warehouse-service/model"
	"warehouse-project-go/warehouse-service/pkg/httpclient"
	"warehouse-project-go/warehouse-service/repository"

	"github.com/gofiber/fiber/v2/log"
)

type WarehouseUsecaseInterface interface {
	GetAllWarehouses(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Warehouse, int64, error)
	GetWarehouseByID(ctx context.Context, id uint) (*model.Warehouse, error)
	CreateWarehouse(ctx context.Context, warehouse *model.Warehouse) error
	UpdateWarehouse(ctx context.Context, warehouse *model.Warehouse) error
	DeleteWarehouse(ctx context.Context, id uint) error

	DetailWarehouseWithProducts(ctx context.Context, id uint) (*model.Warehouse, []httpclient.ProductResponse, error)
	DetailWarehouseProductByID(ctx context.Context, id uint) (*model.WarehouseProduct, *httpclient.ProductResponse, error)
	GetWarehouseProductByProductID(ctx context.Context, productID uint) ([]model.WarehouseProduct, error)
	CreateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error
	UpdateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error
	DeleteWarehouseProduct(ctx context.Context, id uint) error
	DeleteAllProductWarehouseProducts(ctx context.Context, productID uint) error
	GetWarehouseProductByWarehouseAndProduct(ctx context.Context, warehouseID, productID uint) (*model.WarehouseProduct, error)

	GetProductTotalStock(ctx context.Context, productID uint) (int, error)
}

type WarehouseUsecase struct {
	warehouseRepository repository.WarehouseRepositoryInterface
	productClient       httpclient.ProductClientInterface
}

// GetWarehouseProductByWarehouseAndProduct implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) GetWarehouseProductByWarehouseAndProduct(ctx context.Context, warehouseID uint, productID uint) (*model.WarehouseProduct, error) {
	return w.warehouseRepository.GetWarehouseProductByWarehouseAndProduct(ctx, warehouseID, productID)
}

// GetWarehouseProductByProductID implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) GetWarehouseProductByProductID(ctx context.Context, productID uint) ([]model.WarehouseProduct, error) {
	return w.warehouseRepository.GetWarehouseProductByProductID(ctx, productID)
}

// DeleteWarehouseProduct implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) DeleteWarehouseProduct(ctx context.Context, id uint) error {
	return w.warehouseRepository.DeleteWarehouseProduct(ctx, id)
}

// DeleteAllProductWarehouseProducts implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) DeleteAllProductWarehouseProducts(ctx context.Context, productID uint) error {
	log.Infof("[WarehouseUsecase] Deleting all warehouse products for product %d", productID)

	err := w.warehouseRepository.DeleteAllProductWarehouseProducts(ctx, productID)
	if err != nil {
		log.Errorf("[WarehouseUsecase] DeleteAllProductWarehouseProducts - Failed to delete warehouse products for product %d: %v", productID, err)
		return err
	}

	log.Infof("[WarehouseUsecase] Successfully deleted all warehouse products for product %d", productID)
	return nil
}

// UpdateWarehouseProduct implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) UpdateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error {
	return w.warehouseRepository.UpdateWarehouseProduct(ctx, warehouseProduct)
}

// CreateWarehouseProduct implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) CreateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error {
	return w.warehouseRepository.CreateWarehouseProduct(ctx, warehouseProduct)
}

// DetailWarehouseProductByID implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) DetailWarehouseProductByID(ctx context.Context, id uint) (*model.WarehouseProduct, *httpclient.ProductResponse, error) {
	warehouseProduct, err := w.warehouseRepository.DetailWarehouseProductByID(ctx, id)
	if err != nil {
		log.Errorf("[WarehouseUsecase] DetailWarehouseProductByID - 1: %v", err)
		return nil, nil, err
	}

	product, err := w.productClient.GetProductByID(ctx, warehouseProduct.ProductID)
	if err != nil {
		log.Errorf("[WarehouseUsecase] DetailWarehouseProductByID - 2: %v", err)
		return nil, nil, err
	}

	return warehouseProduct, product, nil
}

// DeleteWarehouse implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) DeleteWarehouse(ctx context.Context, id uint) error {
	return w.warehouseRepository.DeleteWarehouse(ctx, id)
}

// UpdateWarehouse implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) UpdateWarehouse(ctx context.Context, warehouse *model.Warehouse) error {
	return w.warehouseRepository.UpdateWarehouse(ctx, warehouse)
}

// CreateWarehouse implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) CreateWarehouse(ctx context.Context, warehouse *model.Warehouse) error {
	return w.warehouseRepository.CreateWarehouse(ctx, warehouse)
}

// GetWarehouseByID implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) GetWarehouseByID(ctx context.Context, id uint) (*model.Warehouse, error) {
	return w.warehouseRepository.GetWarehouseByID(ctx, id)
}

// DetailWarehouseWithProducts implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) DetailWarehouseWithProducts(ctx context.Context, id uint) (*model.Warehouse, []httpclient.ProductResponse, error) {
	warehouse, err := w.warehouseRepository.DetailWarehouse(ctx, id)
	if err != nil {
		log.Errorf("[WarehouseUsecase] DetailWarehouseWithProducts - Failed to get warehouse %d: %v", id, err)
		return nil, nil, err
	}

	var products []httpclient.ProductResponse

	// Jika ada warehouse products, ambil data product dari product-service
	if len(warehouse.WarehouseProducts) > 0 {
		var productIDs []uint
		for _, wp := range warehouse.WarehouseProducts {
			productIDs = append(productIDs, wp.ProductID)
		}

		log.Infof("[WarehouseUsecase] DetailWarehouseWithProducts - Getting %d products for warehouse %d", len(productIDs), id)

		// Ambil data products dari product-service
		products, err = w.productClient.GetProductsByIDs(ctx, productIDs)
		if err != nil {
			// Log error tapi jangan return error, karena warehouse data sudah valid
			log.Warnf("[WarehouseUsecase] DetailWarehouseWithProducts - Failed to get products for warehouse %d: %v", id, err)
			// Return warehouse data tanpa product data
			return warehouse, []httpclient.ProductResponse{}, nil
		}

		log.Infof("[WarehouseUsecase] DetailWarehouseWithProducts - Successfully retrieved %d products for warehouse %d", len(products), id)
	} else {
		log.Infof("[WarehouseUsecase] DetailWarehouseWithProducts - No products found for warehouse %d", id)
	}

	return warehouse, products, nil
}

// GetProductTotalStock implements WarehouseUsecaseInterface.
func (w *WarehouseUsecase) GetProductTotalStock(ctx context.Context, productID uint) (int, error) {
	totalStock, err := w.warehouseRepository.GetProductTotalStock(ctx, productID)
	if err != nil {
		log.Errorf("[WarehouseUsecase] GetProductTotalStock - Failed to get total stock for product %d: %v", productID, err)
		return 0, err
	}

	log.Infof("[WarehouseUsecase] GetProductTotalStock - Successfully retrieved total stock for product %d: %d", productID, totalStock)
	return totalStock, nil
}

func NewWarehouseUsecase(warehouseRepository repository.WarehouseRepositoryInterface, productClient httpclient.ProductClientInterface) WarehouseUsecaseInterface {
	return &WarehouseUsecase{
		warehouseRepository: warehouseRepository,
		productClient:       productClient,
	}
}

func (w *WarehouseUsecase) GetAllWarehouses(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Warehouse, int64, error) {
	// Set default values
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}

	return w.warehouseRepository.GetAllWarehouses(ctx, page, limit, search, sortBy, sortOrder)
}
