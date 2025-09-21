package repository

import (
	"context"
	"fmt"
	"warehouse-project-go/merchant-service/model"
	"warehouse-project-go/merchant-service/pkg/pagination"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type MerchantProductRepositoryInterface interface {
	CreateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error
	GetMerchantProductByID(ctx context.Context, id uint) (*model.MerchantProduct, error)
	GetMerchantProducts(ctx context.Context, params pagination.PaginationParams) ([]model.MerchantProduct, int64, error)
	GetMerchantProductByProductIDAndMerchantID(ctx context.Context, productID uint, merchantID uint) (*model.MerchantProduct, error)
	UpdateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error
	DeleteMerchantProduct(ctx context.Context, id uint) error
	DeleteAllProductMerchantProducts(ctx context.Context, productID uint) error

	GetProductTotalStock(ctx context.Context, productID uint) (int, error)
	ReduceStock(ctx context.Context, merchantID uint, productID uint, quantity int64) error
}

type merchantProductRepository struct {
	db *gorm.DB
}

// CreateMerchantProduct implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) CreateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] CreateMerchantProduct - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	err := m.db.WithContext(ctx).Create(merchantProduct).Error
	if err != nil {
		log.Errorf("[MerchantProductRepository] CreateMerchantProduct - 2: %v", err)
		return err
	}

	return nil
}

// DeleteMerchantProduct implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) DeleteMerchantProduct(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] DeleteMerchantProduct - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	modelMerchantProduct := model.MerchantProduct{}
	err := m.db.WithContext(ctx).Where("id = ?", id).First(&modelMerchantProduct).Error
	if err != nil {
		log.Errorf("[MerchantProductRepository] DeleteMerchantProduct - 2: %v", err)
		return err
	}

	err = m.db.WithContext(ctx).Delete(&modelMerchantProduct).Error
	if err != nil {
		log.Errorf("[MerchantProductRepository] DeleteMerchantProduct - 3: %v", err)
		return err
	}

	return nil
}

// DeleteAllProductMerchantProducts implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) DeleteAllProductMerchantProducts(ctx context.Context, productID uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] DeleteAllProductMerchantProducts - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	log.Infof("[MerchantProductRepository] Deleting all merchant products for product %d", productID)

	// Delete semua merchant products yang terkait dengan product ID
	result := m.db.WithContext(ctx).Where("product_id = ?", productID).Delete(&model.MerchantProduct{})
	if result.Error != nil {
		log.Errorf("[MerchantProductRepository] DeleteAllProductMerchantProducts - 2: %v", result.Error)
		return result.Error
	}

	log.Infof("[MerchantProductRepository] Successfully deleted %d merchant products for product %d", result.RowsAffected, productID)
	return nil
}

// GetMerchantProductByID implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) GetMerchantProductByID(ctx context.Context, id uint) (*model.MerchantProduct, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] GetMerchantProductByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	var merchantProduct model.MerchantProduct
	err := m.db.WithContext(ctx).Preload("Merchant").Where("id = ?", id).First(&merchantProduct).Error
	if err != nil {
		log.Errorf("[MerchantProductRepository] GetMerchantProductByID - 2: %v", err)
		return nil, err
	}

	return &merchantProduct, nil
}

// GetMerchantProducts implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) GetMerchantProducts(ctx context.Context, params pagination.PaginationParams) ([]model.MerchantProduct, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] GetMerchantProducts - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
	}

	modelMerchantProducts := []model.MerchantProduct{}
	totalRecords := int64(0)

	// Buat base query
	baseQuery := m.db.WithContext(ctx).Model(&model.MerchantProduct{})

	// Tambahkan search jika ada
	if params.Search != "" {
		searchTerm := "%" + params.Search + "%"
		baseQuery = baseQuery.Where("stock::text ILIKE ?", searchTerm)
	}

	if params.MerchantID != 0 {
		baseQuery = baseQuery.Where("merchant_id = ?", params.MerchantID)
	}

	if params.ProductID != 0 {
		baseQuery = baseQuery.Where("product_id = ?", params.ProductID)
	}

	// Hitung total records dengan filter yang sama
	if err := baseQuery.Count(&totalRecords).Error; err != nil {
		log.Errorf("[MerchantProductRepository] GetMerchantProducts - 2: %v", err)
		return nil, 0, err
	}

	// Query data dengan pagination
	offset := pagination.GetOffset(params.Page, params.Limit)
	query := baseQuery.Preload("Merchant")

	// Tambahkan sorting
	if params.SortBy != "" {
		query = query.Order(params.SortBy + " " + params.SortOrder)
	} else {
		// Default sorting by ID descending
		query = query.Order("id DESC")
	}

	if err := query.Offset(offset).Limit(params.Limit).Find(&modelMerchantProducts).Error; err != nil {
		log.Errorf("[MerchantProductRepository] GetMerchantProducts - 3: %v", err)
		return nil, 0, err
	}

	return modelMerchantProducts, totalRecords, nil
}

// UpdateMerchantProduct implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) UpdateMerchantProduct(ctx context.Context, merchantProduct *model.MerchantProduct) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] UpdateMerchantProduct - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	// Cek apakah merchant product exists
	existingProduct := model.MerchantProduct{}
	err := m.db.WithContext(ctx).Where("id = ?", merchantProduct.ID).First(&existingProduct).Error
	if err != nil {
		log.Errorf("[MerchantProductRepository] UpdateMerchantProduct - 2: %v", err)
		return err
	}

	// Update hanya field yang diizinkan untuk diubah
	// MerchantID, ProductID, dan WarehouseID tidak boleh diubah
	updates := map[string]interface{}{
		"stock": merchantProduct.Stock,
	}

	err = m.db.WithContext(ctx).Model(&existingProduct).Updates(updates).Error
	if err != nil {
		log.Errorf("[MerchantProductRepository] UpdateMerchantProduct - 3: %v", err)
		return err
	}

	// Copy updated data back to the input struct
	merchantProduct.MerchantID = existingProduct.MerchantID
	merchantProduct.ProductID = existingProduct.ProductID
	merchantProduct.WarehouseID = existingProduct.WarehouseID
	merchantProduct.CreatedAt = existingProduct.CreatedAt
	merchantProduct.UpdatedAt = existingProduct.UpdatedAt

	return nil
}

// GetProductTotalStock implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) GetProductTotalStock(ctx context.Context, productID uint) (int, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetProductTotalStock - 1: %v", ctx.Err())
		return 0, ctx.Err()
	default:
		var totalStock int
		if err := m.db.WithContext(ctx).
			Model(&model.MerchantProduct{}).
			Where("product_id = ?", productID).
			Select("COALESCE(SUM(stock), 0)").
			Scan(&totalStock).Error; err != nil {
			log.Errorf("[Repository] GetProductTotalStock - 2: %v", err)
			return 0, err
		}
		return totalStock, nil
	}
}

// ReduceStock reduces the stock of a specific product for a specific merchant
func (m *merchantProductRepository) ReduceStock(ctx context.Context, merchantID uint, productID uint, quantity int64) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] ReduceStock - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	// Get current merchant product
	var merchantProduct model.MerchantProduct
	err := m.db.WithContext(ctx).
		Where("merchant_id = ? AND product_id = ?", merchantID, productID).
		First(&merchantProduct).Error

	if err != nil {
		log.Errorf("[MerchantProductRepository] ReduceStock - Product not found for merchant %d, product %d: %v", merchantID, productID, err)
		return err
	}

	// Check if stock is sufficient
	if merchantProduct.Stock < int(quantity) {
		log.Errorf("[MerchantProductRepository] ReduceStock - Insufficient stock for merchant %d, product %d. Required: %d, Available: %d",
			merchantID, productID, quantity, merchantProduct.Stock)
		return fmt.Errorf("insufficient stock for product %d. Required: %d, Available: %d", productID, quantity, merchantProduct.Stock)
	}

	// Reduce stock
	newStock := merchantProduct.Stock - int(quantity)

	// Update stock in database
	err = m.db.WithContext(ctx).
		Model(&merchantProduct).
		Update("stock", newStock).Error

	if err != nil {
		log.Errorf("[MerchantProductRepository] ReduceStock - Failed to update stock for merchant %d, product %d: %v", merchantID, productID, err)
		return err
	}

	log.Infof("[MerchantProductRepository] ReduceStock - Successfully reduced stock for merchant %d, product %d. Old stock: %d, Reduced by: %d, New stock: %d",
		merchantID, productID, merchantProduct.Stock, quantity, newStock)

	return nil
}

// GetMerchantProductByProductIDAndMerchantID implements MerchantProductRepositoryInterface.
func (m *merchantProductRepository) GetMerchantProductByProductIDAndMerchantID(ctx context.Context, productID uint, merchantID uint) (*model.MerchantProduct, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantProductRepository] GetMerchantProductByProductIDAndMerchantID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	var merchantProduct model.MerchantProduct
	err := m.db.WithContext(ctx).
		Where("product_id = ? AND merchant_id = ?", productID, merchantID).
		Preload("Merchant").
		First(&merchantProduct).Error

	if err != nil {
		log.Errorf("[MerchantProductRepository] GetMerchantProductByProductIDAndMerchantID - 2: %v", err)
		return nil, err
	}

	log.Infof("[MerchantProductRepository] GetMerchantProductByProductIDAndMerchantID - Found merchant product for product %d, merchant %d", productID, merchantID)
	return &merchantProduct, nil
}

func NewMerchantProductRepository(db *gorm.DB) MerchantProductRepositoryInterface {
	return &merchantProductRepository{db: db}
}
