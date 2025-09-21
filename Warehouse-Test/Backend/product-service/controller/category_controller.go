package controller

import (
	"warehouse-project-go/product-service/controller/request"
	"warehouse-project-go/product-service/controller/response"
	"warehouse-project-go/product-service/model"
	"warehouse-project-go/product-service/pkg/conv"
	"warehouse-project-go/product-service/pkg/pagination"
	"warehouse-project-go/product-service/pkg/validator"
	"warehouse-project-go/product-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type CategoryControllerInterface interface {
	CreateCategory(ctx *fiber.Ctx) error
	GetAllCategories(ctx *fiber.Ctx) error
	GetCategoryByID(ctx *fiber.Ctx) error
	UpdateCategory(ctx *fiber.Ctx) error
	DeleteCategory(ctx *fiber.Ctx) error
}

type categoryController struct {
	categoryUsecase usecase.CategoryUsecase
}

var req request.CreateCategoryRequest

// CreateCategory implements CategoryControllerInterface.
func (c *categoryController) CreateCategory(ctx *fiber.Ctx) error {
	if err := ctx.BodyParser(&req); err != nil {
		log.Errorf("[CategoryController] CreateCategory - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[CategoryController] CreateCategory - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	err := c.categoryUsecase.CreateCategory(ctx.Context(), &model.Category{
		Name:    req.Name,
		Tagline: req.Tagline,
		Photo:   req.Photo,
	})
	if err != nil {
		log.Errorf("[CategoryController] CreateCategory - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create category",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Category created successfully",
	})
}

// DeleteCategory implements CategoryControllerInterface.
func (c *categoryController) DeleteCategory(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	idUint := conv.StringToUint(id)

	err := c.categoryUsecase.DeleteCategory(ctx.Context(), idUint)
	if err != nil {
		log.Errorf("[CategoryController] DeleteCategory - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete category",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Category deleted successfully",
	})
}

// GetAllCategories implements CategoryControllerInterface.
func (c *categoryController) GetAllCategories(ctx *fiber.Ctx) error {
	// Parse query parameters
	var req request.GetAllCategoriesRequest
	if err := ctx.QueryParser(&req); err != nil {
		log.Errorf("[CategoryController] GetAllCategories - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[CategoryController] GetAllCategories - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 10
	}

	// Get categories from usecase
	categories, totalRecords, err := c.categoryUsecase.GetAllCategories(ctx.Context(), req.Page, req.Limit, req.Search, req.SortBy, req.SortOrder)
	if err != nil {
		log.Errorf("[CategoryController] GetAllCategories - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get categories",
		})
	}

	// Convert to response
	var categoryResponses []response.CategoryResponse
	for _, category := range categories {
		categoryResponse := response.CategoryResponse{
			ID:           category.ID,
			Name:         category.Name,
			Tagline:      category.Tagline,
			Photo:        category.Photo,
			CountProduct: len(category.Products),
		}
		categoryResponses = append(categoryResponses, categoryResponse)
	}

	// Calculate pagination info using utility
	paginationInfo := pagination.CalculatePagination(req.Page, req.Limit, totalRecords)

	// Create final response
	response := response.GetAllCategoriesResponse{
		Categories: categoryResponses,
		Pagination: response.PaginationResponse{
			CurrentPage:  paginationInfo.CurrentPage,
			TotalPages:   paginationInfo.TotalPages,
			TotalRecords: paginationInfo.TotalRecords,
			Limit:        paginationInfo.Limit,
			HasNext:      paginationInfo.HasNext,
			HasPrev:      paginationInfo.HasPrev,
		},
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Categories retrieved successfully",
		"data":    response,
	})
}

// GetCategoryByID implements CategoryControllerInterface.
func (c *categoryController) GetCategoryByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	idUint := conv.StringToUint(id)

	category, err := c.categoryUsecase.GetCategoryByID(ctx.Context(), idUint)
	if err != nil {
		log.Errorf("[CategoryController] GetCategoryByID - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get category",
		})
	}

	categoryResponse := response.CategoryResponse{
		ID:           category.ID,
		Name:         category.Name,
		Tagline:      category.Tagline,
		Photo:        category.Photo,
		CountProduct: len(category.Products),
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Category retrieved successfully",
		"data":    categoryResponse,
	})
}

// UpdateCategory implements CategoryControllerInterface.
func (c *categoryController) UpdateCategory(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	idUint := conv.StringToUint(id)

	var req request.CreateCategoryRequest
	if err := ctx.BodyParser(&req); err != nil {
		log.Errorf("[CategoryController] UpdateCategory - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[CategoryController] UpdateCategory - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	err := c.categoryUsecase.UpdateCategory(ctx.Context(), &model.Category{
		ID:      idUint,
		Name:    req.Name,
		Tagline: req.Tagline,
		Photo:   req.Photo,
	})
	if err != nil {
		log.Errorf("[CategoryController] UpdateCategory - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update category",
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Category updated successfully",
	})
}

func NewCategoryController(categoryUsecase usecase.CategoryUsecase) CategoryControllerInterface {
	return &categoryController{
		categoryUsecase: categoryUsecase,
	}
}
