package repository

import (
	"context"
	"errors"
	"warehouse-project-go/warehouse-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type WarehouseRepositoryInterface interface {
	CreateWarehouse(ctx context.Context, warehouse *model.Warehouse) error
	GetAllWarehouses(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Warehouse, int64, error)
	GetWarehouseByID(ctx context.Context, id uint) (*model.Warehouse, error)
	UpdateWarehouse(ctx context.Context, warehouse *model.Warehouse) error
	DeleteWarehouse(ctx context.Context, id uint) error

	DetailWarehouse(ctx context.Context, id uint) (*model.Warehouse, error)
	DetailWarehouseProductByID(ctx context.Context, id uint) (*model.WarehouseProduct, error)
	GetWarehouseProductByWarehouseAndProduct(ctx context.Context, warehouseID, productID uint) (*model.WarehouseProduct, error)
	GetWarehouseProductByProductID(ctx context.Context, productID uint) ([]model.WarehouseProduct, error)
	CreateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error
	UpdateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error
	DeleteWarehouseProduct(ctx context.Context, id uint) error
	DeleteAllProductWarehouseProducts(ctx context.Context, productID uint) error

	GetProductTotalStock(ctx context.Context, productID uint) (int, error)
}

type WarehouseRepository struct {
	db *gorm.DB
}

// GetWarehouseProductByProductID implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) GetWarehouseProductByProductID(ctx context.Context, productID uint) ([]model.WarehouseProduct, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetWarehouseProductByProductID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	var warehouseProduct []model.WarehouseProduct
	if err := w.db.WithContext(ctx).Preload("Warehouse", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name")
	}).Find(&warehouseProduct, "product_id = ?", productID).Error; err != nil {
		log.Errorf("[Repository] GetWarehouseProductByProductID - 2: %v", err)
		return nil, err
	}
	return warehouseProduct, nil
}

// DeleteWarehouseProduct implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) DeleteWarehouseProduct(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DeleteWarehouseProduct - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		modelWarehouseProduct := model.WarehouseProduct{}
		if err := w.db.WithContext(ctx).First(&modelWarehouseProduct, id).Error; err != nil {
			log.Errorf("[Repository] DeleteWarehouseProduct - 2: %v", err)
			return err
		}

		return w.db.WithContext(ctx).Delete(&modelWarehouseProduct).Error
	}
}

// DeleteAllProductWarehouseProducts implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) DeleteAllProductWarehouseProducts(ctx context.Context, productID uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DeleteAllProductWarehouseProducts - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	log.Infof("[Repository] Deleting all warehouse products for product %d", productID)

	// Delete semua warehouse products yang terkait dengan product ID
	result := w.db.WithContext(ctx).Where("product_id = ?", productID).Delete(&model.WarehouseProduct{})
	if result.Error != nil {
		log.Errorf("[Repository] DeleteAllProductWarehouseProducts - 2: %v", result.Error)
		return result.Error
	}

	log.Infof("[Repository] Successfully deleted %d warehouse products for product %d", result.RowsAffected, productID)
	return nil
}

// UpdateWarehouseProduct implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) UpdateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] UpdateWarehouseProduct - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		modelWarehouseProduct := model.WarehouseProduct{}
		if err := w.db.WithContext(ctx).First(&modelWarehouseProduct, warehouseProduct.ID).Error; err != nil {
			log.Errorf("[Repository] UpdateWarehouseProduct - 2: %v", err)
			return err
		}

		modelWarehouseProduct.Stock = warehouseProduct.Stock
		modelWarehouseProduct.WarehouseID = warehouseProduct.WarehouseID
		modelWarehouseProduct.ProductID = warehouseProduct.ProductID

		return w.db.WithContext(ctx).Save(&modelWarehouseProduct).Error
	}
}

// CreateWarehouseProduct implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) CreateWarehouseProduct(ctx context.Context, warehouseProduct *model.WarehouseProduct) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] CreateWarehouseProduct - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		return w.db.WithContext(ctx).Create(warehouseProduct).Error
	}
}

// DetailWarehouseProductByID implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) DetailWarehouseProductByID(ctx context.Context, id uint) (*model.WarehouseProduct, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DetailWarehouseProductByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var warehouseProduct model.WarehouseProduct
		if err := w.db.WithContext(ctx).Select("id", "product_id", "stock", "warehouse_id").Preload("Warehouse", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "photo", "phone")
		}).
			First(&warehouseProduct, id).Error; err != nil {
			log.Errorf("[Repository] DetailWarehouseProductByID - 2: %v", err)
			return nil, err
		}
		return &warehouseProduct, nil
	}
}

// DetailWarehouse implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) DetailWarehouse(ctx context.Context, id uint) (*model.Warehouse, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DetailWarehouse - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	var warehouse model.Warehouse
	if err := w.db.WithContext(ctx).Select("id", "name", "photo", "phone").
		Preload("WarehouseProducts", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "product_id", "stock", "warehouse_id")
		}).First(&warehouse, id).Error; err != nil {
		log.Errorf("[Repository] DetailWarehouse - 2: %v", err)
		return nil, err
	}

	return &warehouse, nil
}

// DeleteWarehouse implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) DeleteWarehouse(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DeleteWarehouse - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	modelWarehouse := model.Warehouse{}
	if err := w.db.WithContext(ctx).Preload("WarehouseProducts").First(&modelWarehouse, id).Error; err != nil {
		log.Errorf("[Repository] DeleteWarehouse - 2: %v", err)
		return err
	}

	if len(modelWarehouse.WarehouseProducts) > 0 {
		log.Errorf("[Repository] DeleteWarehouse - 3: warehouse has products")
		return errors.New("warehouse has products")
	}

	return w.db.WithContext(ctx).Delete(&modelWarehouse).Error
}

// UpdateWarehouse implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) UpdateWarehouse(ctx context.Context, warehouse *model.Warehouse) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] UpdateWarehouse - 1: %v", ctx.Err())
		return ctx.Err()
	default:

	}

	modelWarehouse := model.Warehouse{}
	if err := w.db.WithContext(ctx).First(&modelWarehouse, warehouse.ID).Error; err != nil {
		log.Errorf("[Repository] UpdateWarehouse - 2: %v", err)
		return err
	}

	modelWarehouse.Name = warehouse.Name
	modelWarehouse.Address = warehouse.Address
	modelWarehouse.Photo = warehouse.Photo
	modelWarehouse.Phone = warehouse.Phone

	return w.db.WithContext(ctx).Save(&modelWarehouse).Error
}

// GetWarehouseByID implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) GetWarehouseByID(ctx context.Context, id uint) (*model.Warehouse, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetWarehouseByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var warehouse model.Warehouse
		if err := w.db.WithContext(ctx).Select("id", "name", "address", "photo", "phone", "created_at", "updated_at").Preload("WarehouseProducts").First(&warehouse, id).Error; err != nil {
			log.Errorf("[Repository] GetWarehouseByID - 2: %v", err)
			return nil, err
		}
		return &warehouse, nil
	}
}

// CreateWarehouse implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) CreateWarehouse(ctx context.Context, warehouse *model.Warehouse) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] CreateWarehouse - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		return w.db.WithContext(ctx).Create(warehouse).Error
	}
}

// GetAllWarehouses implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) GetAllWarehouses(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Warehouse, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetAllWarehouses - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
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

		// Calculate offset
		offset := (page - 1) * limit

		// Build query
		query := w.db.WithContext(ctx).Model(&model.Warehouse{})

		// Add search filter if provided
		if search != "" {
			query = query.Where("name ILIKE ? OR address ILIKE ?", "%"+search+"%", "%"+search+"%")
		}

		// Get total count
		var totalRecords int64
		if err := query.Count(&totalRecords).Error; err != nil {
			log.Errorf("[Repository] GetAllWarehouses - Count error: %v", err)
			return nil, 0, err
		}

		// Get paginated data
		var warehouses []model.Warehouse
		if err := query.Preload("WarehouseProducts").
			Select("id", "name", "address", "photo", "phone", "created_at", "updated_at").
			Order(sortBy + " " + sortOrder).
			Offset(offset).
			Limit(limit).
			Find(&warehouses).Error; err != nil {
			log.Errorf("[Repository] GetAllWarehouses - 2: %v", err)
			return nil, 0, err
		}

		return warehouses, totalRecords, nil
	}
}

// GetWarehouseProductByWarehouseAndProduct implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) GetWarehouseProductByWarehouseAndProduct(ctx context.Context, warehouseID, productID uint) (*model.WarehouseProduct, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetWarehouseProductByWarehouseAndProduct - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var warehouseProduct model.WarehouseProduct
		if err := w.db.WithContext(ctx).
			Where("warehouse_id = ? AND product_id = ?", warehouseID, productID).
			First(&warehouseProduct).Error; err != nil {
			log.Errorf("[Repository] GetWarehouseProductByWarehouseAndProduct - 2: %v", err)
			return nil, err
		}
		return &warehouseProduct, nil
	}
}

// GetProductTotalStock implements WarehouseRepositoryInterface.
func (w *WarehouseRepository) GetProductTotalStock(ctx context.Context, productID uint) (int, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetProductTotalStock - 1: %v", ctx.Err())
		return 0, ctx.Err()
	default:
		var totalStock int
		if err := w.db.WithContext(ctx).
			Model(&model.WarehouseProduct{}).
			Where("product_id = ?", productID).
			Select("COALESCE(SUM(stock), 0)").
			Scan(&totalStock).Error; err != nil {
			log.Errorf("[Repository] GetProductTotalStock - 2: %v", err)
			return 0, err
		}
		return totalStock, nil
	}
}

func NewWarehouseRepository(db *gorm.DB) WarehouseRepositoryInterface {
	return &WarehouseRepository{db: db}
}
