package repository

import (
	"context"
	"warehouse-project-go/product-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type ProductRepositoryInterface interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	GetAllProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Product, int64, error)
	GetProductByID(ctx context.Context, id uint) (*model.Product, error)
	GetProductByBarcode(ctx context.Context, barcode string) (*model.Product, error)
	UpdateProduct(ctx context.Context, product *model.Product) error
	DeleteProduct(ctx context.Context, id uint) error
}

type productRepository struct {
	db *gorm.DB
}

// DeleteProduct implements ProductRepositoryInterface.
func (r *productRepository) DeleteProduct(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DeleteProduct-1: Context cancelled")
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelProduct := model.Product{}

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&modelProduct).Error; err != nil {
		log.Errorf("[Repository] DeleteProduct-2: %v", err)
		return err
	}

	// Delete the product
	if err := r.db.WithContext(ctx).Delete(&modelProduct).Error; err != nil {
		log.Errorf("[Repository] DeleteProduct-3: %v", err)
		return err
	}

	log.Infof("[Repository] DeleteProduct - Successfully deleted product with ID: %d", id)
	return nil
}

// GetProductByID implements ProductRepositoryInterface.
func (r *productRepository) GetProductByID(ctx context.Context, id uint) (*model.Product, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetProductByID-1: Context cancelled")
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	modelProduct := model.Product{}
	if err := r.db.WithContext(ctx).Where("id = ?", id).Preload("Category", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name", "photo")
	}).Select("id", "name", "barcode", "price", "about", "category_id", "created_at", "thumbnail", "is_popular").
		First(&modelProduct).Error; err != nil {
		log.Errorf("[Repository] GetProductByID-2: %v", err)
		return nil, err
	}

	return &modelProduct, nil
}

// GetProductByBarcode implements ProductRepositoryInterface.
func (r *productRepository) GetProductByBarcode(ctx context.Context, barcode string) (*model.Product, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetProductByBarcode-1: Context cancelled")
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	modelProduct := model.Product{}
	if err := r.db.WithContext(ctx).Where("barcode = ?", barcode).Preload("Category", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "name", "photo")
	}).Select("id", "name", "barcode", "price", "about", "category_id", "created_at", "thumbnail", "is_popular").
		First(&modelProduct).Error; err != nil {
		log.Errorf("[Repository] GetProductByBarcode-2: %v", err)
		return nil, err
	}

	return &modelProduct, nil
}

// UpdateProduct implements ProductRepositoryInterface.
func (r *productRepository) UpdateProduct(ctx context.Context, product *model.Product) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] UpdateProduct-1: Context cancelled")
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	// Cek apakah product exists
	existingProduct := model.Product{}
	if err := r.db.WithContext(ctx).Where("id = ?", product.ID).First(&existingProduct).Error; err != nil {
		log.Errorf("[Repository] UpdateProduct-2: %v", err)
		return err
	}

	// Update fields yang diizinkan
	updates := map[string]interface{}{
		"name":        product.Name,
		"barcode":     product.Barcode,
		"price":       product.Price,
		"about":       product.About,
		"category_id": product.CategoryID,
		"thumbnail":   product.Thumbnail,
		"is_popular":  product.IsPopular,
		"updated_at":  product.UpdatedAt,
	}

	return r.db.Model(&existingProduct).Updates(updates).Error
}

func NewProductRepository(db *gorm.DB) ProductRepositoryInterface {
	return &productRepository{db: db}
}

func (r *productRepository) CreateProduct(ctx context.Context, product *model.Product) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] CreateProduct-1: Context cancelled")
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	return r.db.Create(product).Error
}

func (r *productRepository) GetAllProducts(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Product, int64, error) {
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
	query := r.db.Model(&model.Product{})

	// Add search filter if provided
	if search != "" {
		query = query.Where("name ILIKE ? OR about ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Get total count
	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[GetAllProducts - Count error] Failed to count products")
		return nil, 0, err
	}

	// Get paginated data
	var products []model.Product
	if err := query.Select("id", "name", "barcode", "price", "about", "category_id", "thumbnail", "is_popular").
		Preload("Category", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "photo")
		}).
		Order(sortBy + " " + sortOrder).
		Offset(offset).
		Limit(limit).
		Find(&products).Error; err != nil {
		log.Errorf("[GetAllProducts - 1] Failed to get all products")
		return nil, 0, err
	}

	return products, totalRecords, nil
}
