package repository

import (
	"context"
	"errors"
	"warehouse-project-go/product-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type CategoryRepository interface {
	CreateCategory(ctx context.Context, category *model.Category) error
	GetAllCategories(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Category, int64, error)
	GetCategoryByID(ctx context.Context, id uint) (*model.Category, error)
	UpdateCategory(ctx context.Context, category *model.Category) error
	DeleteCategory(ctx context.Context, id uint) error
}

type categoryRepository struct {
	db *gorm.DB
}

// CreateCategory implements CategoryRepository.
func (c *categoryRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] CreateCategory: Context cancelled")
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	return c.db.WithContext(ctx).Create(category).Error
}

// DeleteCategory implements CategoryRepository.
func (c *categoryRepository) DeleteCategory(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DeleteCategory-1: Context cancelled")
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelCategory := model.Category{}

	if err := c.db.WithContext(ctx).Where("id = ?", id).Preload("Products").First(&modelCategory).Error; err != nil {
		log.Errorf("[Repository] DeleteCategory-2: %v", err)
		return err
	}

	if len(modelCategory.Products) > 0 {
		err := errors.New("400")
		log.Errorf("[Repository] DeleteCategory-3: Category is associated with products")
		return err
	}

	if err := c.db.WithContext(ctx).Delete(&modelCategory).Error; err != nil {
		log.Errorf("[Repository] DeleteCategory-4: %v", err)
		return err
	}

	return nil
}

// GetAllCategories implements CategoryRepository.
func (c *categoryRepository) GetAllCategories(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Category, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetAllCategories-1: Context cancelled")
		return nil, 0, ctx.Err()
	default:
		// Proceed with database operation
	}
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
	query := c.db.Model(&model.Category{})

	// Add search filter if provided
	if search != "" {
		query = query.Where("name ILIKE ? OR tagline ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Get total count
	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[Repository] GetAllCategories-2: Failed to count categories: %v", err)
		return nil, 0, err
	}

	// Get paginated data
	var modelCategories []model.Category
	if err := query.Order(sortBy + " " + sortOrder).
		WithContext(ctx).
		Preload("Products").
		Offset(offset).
		Limit(limit).
		Find(&modelCategories).Error; err != nil {
		log.Errorf("[Repository] GetAllCategories-3: Failed to get all categories: %v", err)
		return nil, 0, err
	}

	return modelCategories, totalRecords, nil
}

// GetCategoryByID implements CategoryRepository.
func (c *categoryRepository) GetCategoryByID(ctx context.Context, id uint) (*model.Category, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetCategoryByID-1: Context cancelled")
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	modelCategory := model.Category{}

	if err := c.db.WithContext(ctx).Where("id = ?", id).Preload("Products").First(&modelCategory).Error; err != nil {
		log.Errorf("[Repository] GetCategoryByID-2: %v", err)
		return nil, err
	}

	return &modelCategory, nil
}

// UpdateCategory implements CategoryRepository.
func (c *categoryRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] UpdateCategory-1: Context cancelled")
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelCategory := model.Category{}

	if err := c.db.WithContext(ctx).Where("id = ?", category.ID).Preload("Products").First(&modelCategory).Error; err != nil {
		log.Errorf("[Repository] UpdateCategory-2: %v", err)
		return err
	}

	modelCategory.Name = category.Name
	modelCategory.Tagline = category.Tagline
	modelCategory.Photo = category.Photo

	return c.db.WithContext(ctx).Save(&modelCategory).Error
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}
