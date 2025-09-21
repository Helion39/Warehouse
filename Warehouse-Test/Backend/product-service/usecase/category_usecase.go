package usecase

import (
	"context"
	"warehouse-project-go/product-service/model"
	"warehouse-project-go/product-service/repository"

	"github.com/gofiber/fiber/v2/log"
)

type CategoryUsecase interface {
	CreateCategory(ctx context.Context, category *model.Category) error
	GetAllCategories(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Category, int64, error)
	GetCategoryByID(ctx context.Context, id uint) (*model.Category, error)
	UpdateCategory(ctx context.Context, category *model.Category) error
	DeleteCategory(ctx context.Context, id uint) error
}

type categoryUsecase struct {
	categoryRepo repository.CategoryRepository
}

// CreateCategory implements CategoryUsecase.
func (c *categoryUsecase) CreateCategory(ctx context.Context, category *model.Category) error {
	return c.categoryRepo.CreateCategory(ctx, category)
}

// DeleteCategory implements CategoryUsecase.
func (c *categoryUsecase) DeleteCategory(ctx context.Context, id uint) error {
	return c.categoryRepo.DeleteCategory(ctx, id)
}

// GetAllCategories implements CategoryUsecase.
func (c *categoryUsecase) GetAllCategories(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.Category, int64, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get categories from repository
	categories, totalRecords, err := c.categoryRepo.GetAllCategories(ctx, page, limit, search, sortBy, sortOrder)
	if err != nil {
		log.Errorf("[Usecase] GetAllCategories-1: Failed to get all categories")
		return nil, 0, err
	}

	return categories, totalRecords, nil
}

// GetCategoryByID implements CategoryUsecase.
func (c *categoryUsecase) GetCategoryByID(ctx context.Context, id uint) (*model.Category, error) {
	return c.categoryRepo.GetCategoryByID(ctx, id)
}

// UpdateCategory implements CategoryUsecase.
func (c *categoryUsecase) UpdateCategory(ctx context.Context, category *model.Category) error {
	return c.categoryRepo.UpdateCategory(ctx, category)
}

func NewCategoryUsecase(categoryRepo repository.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{categoryRepo: categoryRepo}
}
