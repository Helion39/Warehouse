package controller

import (
	"warehouse-project-go/product-service/controller/request"
	"warehouse-project-go/product-service/controller/response"
	"warehouse-project-go/product-service/model"
	"warehouse-project-go/product-service/pkg/conv"
	"warehouse-project-go/product-service/pkg/errors"
	"warehouse-project-go/product-service/pkg/pagination"
	"warehouse-project-go/product-service/pkg/validator"
	"warehouse-project-go/product-service/usecase"

	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type ProductControllerInterface interface {
	CreateProduct(ctx *fiber.Ctx) error
	GetAllProducts(ctx *fiber.Ctx) error
	GetProductByID(ctx *fiber.Ctx) error
	GetProductByBarcode(ctx *fiber.Ctx) error
	UpdateProduct(ctx *fiber.Ctx) error
	DeleteProduct(ctx *fiber.Ctx) error
}

type productController struct {
	productUsecase usecase.ProductUsecaseInterface
}

var reqProduct request.CreateProductRequest

// CreateProduct implements ProductControllerInterface.
func (p *productController) CreateProduct(ctx *fiber.Ctx) error {
	var req request.CreateProductRequest
	if err := ctx.BodyParser(&req); err != nil {
		log.Errorf("[ProductController] CreateProduct - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[ProductController] CreateProduct - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	product := &model.Product{
		Name:       req.Name,
		Barcode:    req.Barcode,
		About:      req.About,
		Price:      req.Price,
		Thumbnail:  req.Thumbnail,
		IsPopular:  req.IsPopular,
		CategoryID: req.CategoryID,
	}

	if err := p.productUsecase.CreateProduct(ctx.Context(), product); err != nil {
		log.Errorf("[ProductController] CreateProduct - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create product",
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Product created successfully",
		"data":    product,
	})
}

func (p *productController) DeleteProduct(ctx *fiber.Ctx) error {
	idStr := ctx.Params("id")
	id := conv.StringToUint(idStr)

	err := p.productUsecase.DeleteProduct(ctx.Context(), id)
	if err != nil {
		log.Errorf("[ProductController] DeleteProduct - 1: %v", err)

		// Custom error handling berdasarkan jenis error
		var statusCode int
		var message string
		var details map[string]interface{}

		switch e := err.(type) {
		case *errors.ProductNotFoundError:
			statusCode = fiber.StatusNotFound
			message = "Product not found"
			details = map[string]interface{}{
				"product_id": e.ProductID,
			}
		case *errors.ProductHasStockError:
			statusCode = fiber.StatusBadRequest
			message = "Cannot delete product. Product still has stock in warehouse and/or merchant."
			details = map[string]interface{}{
				"product_id":      e.ProductID,
				"warehouse_stock": e.WarehouseStock,
				"merchant_stock":  e.MerchantStock,
				"total_stock":     e.WarehouseStock + e.MerchantStock,
			}
		case *errors.WarehouseServiceError:
			statusCode = fiber.StatusServiceUnavailable
			message = "Warehouse service is temporarily unavailable. Please try again later."
			details = map[string]interface{}{
				"product_id": e.ProductID,
				"service":    "warehouse",
			}
		case *errors.MerchantServiceError:
			statusCode = fiber.StatusServiceUnavailable
			message = "Merchant service is temporarily unavailable. Please try again later."
			details = map[string]interface{}{
				"product_id": e.ProductID,
				"service":    "merchant",
			}
		default:
			statusCode = fiber.StatusInternalServerError
			message = "Failed to delete product. Please try again later."
			details = map[string]interface{}{
				"error": err.Error(),
			}
		}

		return ctx.Status(statusCode).JSON(fiber.Map{
			"message": message,
			"details": details,
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product deleted successfully",
	})
}

// GetAllProducts implements ProductControllerInterface.
func (p *productController) GetAllProducts(ctx *fiber.Ctx) error {
	// Parse query parameters
	var req request.GetAllProductsRequest
	if err := ctx.QueryParser(&req); err != nil {
		log.Errorf("[ProductController] GetAllProducts - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[ProductController] GetAllProducts - 2: %v", err)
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

	// Get products from usecase
	products, totalRecords, err := p.productUsecase.GetAllProducts(ctx.Context(), req.Page, req.Limit, req.Search, req.SortBy, req.SortOrder)
	if err != nil {
		log.Errorf("[ProductController] GetAllProducts - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get products",
		})
	}

	// Convert to response
	var productResponses []response.ProductResponse
	for _, product := range products {
		productResponse := response.ProductResponse{
			ID:        product.ID,
			Name:      product.Name,
			Barcode:   product.Barcode,
			About:     product.About,
			Price:     product.Price,
			Thumbnail: product.Thumbnail,
			IsPopular: product.IsPopular,
			Category: response.CategoryResponse{
				ID:    product.CategoryID,
				Name:  product.Category.Name,
				Photo: product.Category.Photo,
			},
		}
		productResponses = append(productResponses, productResponse)
	}

	// Calculate pagination info using utility
	paginationInfo := pagination.CalculatePagination(req.Page, req.Limit, totalRecords)

	// Create final response
	response := response.GetAllProductsResponse{
		Products: productResponses,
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
		"message": "Products retrieved successfully",
		"data":    response,
	})
}

// GetProductByID implements ProductControllerInterface.
func (p *productController) GetProductByID(ctx *fiber.Ctx) error {
	idStr := ctx.Params("id")
	id := conv.StringToUint(idStr)

	product, err := p.productUsecase.GetProductByID(ctx.Context(), id)
	if err != nil {
		log.Errorf("[ProductController] GetProductByID - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get product",
		})
	}

	productResponse := response.ProductResponse{
		ID:        product.ID,
		Name:      product.Name,
		Barcode:   product.Barcode,
		About:     product.About,
		Price:     product.Price,
		Thumbnail: product.Thumbnail,
		IsPopular: product.IsPopular,
		Category: response.CategoryResponse{
			ID:    product.CategoryID,
			Name:  product.Category.Name,
			Photo: product.Category.Photo,
		},
	}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product retrieved successfully",
		"data":    productResponse,
	})
}

// GetProductByBarcode implements ProductControllerInterface.
func (p *productController) GetProductByBarcode(ctx *fiber.Ctx) error {
	barcode := ctx.Params("barcode")

	product, err := p.productUsecase.GetProductByBarcode(ctx.Context(), barcode)
	if err != nil {
		log.Errorf("[ProductController] GetProductByBarcode - 1: %v", err)
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Product not found",
		})
	}

	productResponse := response.ProductResponse{
		ID:        product.ID,
		Name:      product.Name,
		Barcode:   product.Barcode,
		About:     product.About,
		Price:     product.Price,
		Thumbnail: product.Thumbnail,
		IsPopular: product.IsPopular,
		Category: response.CategoryResponse{
			ID:    product.CategoryID,
			Name:  product.Category.Name,
			Photo: product.Category.Photo,
		},
	}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product retrieved successfully",
		"data":    productResponse,
	})
}

// UpdateProduct implements ProductControllerInterface.
func (p *productController) UpdateProduct(ctx *fiber.Ctx) error {
	idStr := ctx.Params("id")
	id := conv.StringToUint(idStr)

	var reqProduct request.CreateProductRequest
	if err := ctx.BodyParser(&reqProduct); err != nil {
		log.Errorf("[ProductController] UpdateProduct - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	if err := validator.ValidateStruct(reqProduct); err != nil {
		log.Errorf("[ProductController] UpdateProduct - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	now := time.Now()
	err := p.productUsecase.UpdateProduct(ctx.Context(), &model.Product{
		ID:         id,
		Name:       reqProduct.Name,
		Barcode:    reqProduct.Barcode,
		About:      reqProduct.About,
		Price:      reqProduct.Price,
		CategoryID: reqProduct.CategoryID,
		Thumbnail:  reqProduct.Thumbnail,
		IsPopular:  reqProduct.IsPopular,
		UpdatedAt:  &now,
	})
	if err != nil {
		log.Errorf("[ProductController] UpdateProduct - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update product",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product updated successfully",
	})
}

func NewProductController(productUsecase usecase.ProductUsecaseInterface) ProductControllerInterface {
	return &productController{productUsecase: productUsecase}
}
