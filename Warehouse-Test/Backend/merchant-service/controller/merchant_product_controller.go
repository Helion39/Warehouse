package controller

import (
	"warehouse-project-go/merchant-service/controller/request"
	"warehouse-project-go/merchant-service/controller/response"
	"warehouse-project-go/merchant-service/model"
	"warehouse-project-go/merchant-service/pkg/conv"
	"warehouse-project-go/merchant-service/pkg/httpclient"
	"warehouse-project-go/merchant-service/pkg/pagination"
	"warehouse-project-go/merchant-service/pkg/validator"
	"warehouse-project-go/merchant-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type MerchantProductControllerInterface interface {
	CreateMerchantProduct(c *fiber.Ctx) error
	GetMerchantProductByID(c *fiber.Ctx) error
	GetMerchantProducts(c *fiber.Ctx) error
	GetMerchantProductByBarcode(c *fiber.Ctx) error
	UpdateMerchantProduct(c *fiber.Ctx) error
	DeleteMerchantProduct(c *fiber.Ctx) error
	DeleteAllProductMerchantProducts(c *fiber.Ctx) error

	GetProductTotalStock(c *fiber.Ctx) error
}

type merchantProductController struct {
	merchantProductUsecase usecase.MerchantProductUsecaseInterface
}

func NewMerchantProductController(merchantProductUsecase usecase.MerchantProductUsecaseInterface) MerchantProductControllerInterface {
	return &merchantProductController{
		merchantProductUsecase: merchantProductUsecase,
	}
}

// CreateMerchantProduct implements MerchantProductControllerInterface.
func (m *merchantProductController) CreateMerchantProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	var req request.MerchantProductCreateRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[MerchantProductController] CreateMerchantProduct - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[MerchantProductController] CreateMerchantProduct - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	reqModel := model.MerchantProduct{
		MerchantID:  req.MerchantID,
		ProductID:   req.ProductID,
		Stock:       req.Stock,
		WarehouseID: req.WarehouseID,
	}

	err := m.merchantProductUsecase.CreateMerchantProduct(ctx, &reqModel)
	if err != nil {
		log.Errorf("[MerchantProductController] CreateMerchantProduct - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create merchant product",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Merchant product created successfully",
	})
}

// DeleteMerchantProduct implements MerchantProductControllerInterface.
func (m *merchantProductController) DeleteMerchantProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id := conv.StringToUint(idStr)

	err := m.merchantProductUsecase.DeleteMerchantProduct(ctx, uint(id))
	if err != nil {
		log.Errorf("[MerchantProductController] DeleteMerchantProduct - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete merchant product",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant product deleted successfully",
	})
}

// DeleteAllProductMerchantProducts implements MerchantProductControllerInterface.
func (m *merchantProductController) DeleteAllProductMerchantProducts(c *fiber.Ctx) error {
	ctx := c.Context()

	productIDStr := c.Params("product_id")
	productID := conv.StringToUint(productIDStr)

	err := m.merchantProductUsecase.DeleteAllProductMerchantProducts(ctx, productID)
	if err != nil {
		log.Errorf("[MerchantProductController] DeleteAllProductMerchantProducts - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete all merchant products for product",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "All merchant products for product deleted successfully",
	})
}

// GetMerchantProductByID implements MerchantProductControllerInterface.
func (m *merchantProductController) GetMerchantProductByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id := conv.StringToUint(idStr)

	merchantProduct, product, warehouse, err := m.merchantProductUsecase.GetMerchantProductByID(c.Context(), uint(id))
	if err != nil {
		log.Errorf("[MerchantProductController] GetMerchantProductByID - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get merchant product",
			"error":   err.Error(),
		})
	}

	// Map product and warehouse data to response
	productResponse := httpclient.MapProductToMerchantProduct(product)
	warehouseResponse := httpclient.MapWarehouseToMerchantProduct(warehouse)

	productResponse.ID = merchantProduct.ID
	productResponse.MerchantID = merchantProduct.MerchantID
	productResponse.Stock = merchantProduct.Stock
	productResponse.WarehouseID = merchantProduct.WarehouseID
	productResponse.WarehouseName = warehouseResponse.WarehouseName
	productResponse.WarehousePhoto = warehouseResponse.WarehousePhoto
	productResponse.WarehousePhone = warehouseResponse.WarehousePhone

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Success get merchant product",
		"data":    productResponse,
	})
}

// GetMerchantProductByBarcode implements MerchantProductControllerInterface.
func (m *merchantProductController) GetMerchantProductByBarcode(c *fiber.Ctx) error {
	barcode := c.Params("barcode")
	merchantIDStr := c.Query("merchant_id")

	if merchantIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "merchant_id is required",
		})
	}

	merchantID := conv.StringToUint(merchantIDStr)

	merchantProduct, product, warehouse, err := m.merchantProductUsecase.GetMerchantProductByBarcode(c.Context(), barcode, merchantID)
	if err != nil {
		log.Errorf("[MerchantProductController] GetMerchantProductByBarcode - 1: %v", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Merchant product not found",
		})
	}

	// Map product and warehouse data to response
	productResponse := httpclient.MapProductToMerchantProduct(product)
	warehouseResponse := httpclient.MapWarehouseToMerchantProduct(warehouse)

	productResponse.ID = merchantProduct.ID
	productResponse.MerchantID = merchantProduct.MerchantID
	productResponse.Stock = merchantProduct.Stock
	productResponse.WarehouseID = merchantProduct.WarehouseID
	productResponse.WarehouseName = warehouseResponse.WarehouseName
	productResponse.WarehousePhoto = warehouseResponse.WarehousePhoto
	productResponse.WarehousePhone = warehouseResponse.WarehousePhone

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Success get merchant product by barcode",
		"data":    productResponse,
	})
}

// GetMerchantProducts implements MerchantProductControllerInterface.
func (m *merchantProductController) GetMerchantProducts(c *fiber.Ctx) error {
	ctx := c.Context()

	// Parse query parameters
	var req request.GetMerchantProductsRequest
	if err := c.QueryParser(&req); err != nil {
		log.Errorf("[MerchantProductController] GetMerchantProducts - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[MerchantProductController] GetMerchantProducts - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 10
	}

	// Convert to pagination params
	params := pagination.PaginationParams{
		Page:       req.Page,
		Limit:      req.Limit,
		Search:     req.Search,
		SortBy:     req.SortBy,
		SortOrder:  req.SortOrder,
		MerchantID: req.MerchantID,
		ProductID:  req.ProductID,
	}

	merchantProducts, products, warehouses, totalRecords, err := m.merchantProductUsecase.GetMerchantProducts(ctx, params)
	if err != nil {
		log.Errorf("[MerchantProductController] GetMerchantProducts - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get merchant products",
			"error":   err.Error(),
		})
	}

	// Map products and warehouses to response
	var productResponses []response.MerchantProduct
	productMap := make(map[uint]*httpclient.ProductResponse)
	warehouseMap := make(map[uint]*httpclient.WarehouseResponse)

	// Create map for quick lookup
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}
	for i := range warehouses {
		warehouseMap[warehouses[i].ID] = &warehouses[i]
	}

	// Combine merchant product data with product and warehouse data
	for _, mp := range merchantProducts {
		productResponse := response.MerchantProduct{
			ID:          mp.ID,
			MerchantID:  mp.MerchantID,
			ProductID:   mp.ProductID,
			Stock:       mp.Stock,
			WarehouseID: mp.WarehouseID,
		}

		// Add product details if available
		if product, exists := productMap[mp.ProductID]; exists {
			productResponse.ProductName = product.Name
			productResponse.ProductAbout = product.About
			productResponse.ProductPhoto = product.Thumbnail
			productResponse.ProductPrice = int(product.Price)
			productResponse.ProductCategory = product.Category.Name
			productResponse.ProductCategoryPhoto = product.Category.Photo
		}

		// Add warehouse details if available
		if warehouse, exists := warehouseMap[mp.WarehouseID]; exists {
			productResponse.WarehouseName = warehouse.Name
			productResponse.WarehousePhoto = warehouse.Photo
			productResponse.WarehousePhone = warehouse.Phone
		}

		productResponses = append(productResponses, productResponse)
	}

	// Calculate pagination info using utility
	paginationInfo := pagination.CalculatePagination(req.Page, req.Limit, totalRecords)

	// Create final response
	response := response.GetAllMerchantProductsResponse{
		MerchantProducts: productResponses,
		Pagination: response.PaginationResponse{
			CurrentPage:  paginationInfo.CurrentPage,
			TotalPages:   paginationInfo.TotalPages,
			TotalRecords: paginationInfo.TotalRecords,
			Limit:        paginationInfo.Limit,
			HasNext:      paginationInfo.HasNext,
			HasPrev:      paginationInfo.HasPrev,
		},
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant products retrieved successfully",
		"data":    response,
	})
}

// UpdateMerchantProduct implements MerchantProductControllerInterface.
func (m *merchantProductController) UpdateMerchantProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id := conv.StringToUint(idStr)

	var req request.MerchantProductCreateRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[MerchantProductController] UpdateMerchantProduct - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	reqModel := model.MerchantProduct{
		ID:          id,
		MerchantID:  req.MerchantID,
		ProductID:   req.ProductID,
		Stock:       req.Stock,
		WarehouseID: req.WarehouseID,
	}

	if err := m.merchantProductUsecase.UpdateMerchantProduct(ctx, &reqModel); err != nil {
		log.Errorf("[MerchantProductController] UpdateMerchantProduct - 2: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update merchant product",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant product updated successfully",
	})
}

// GetProductTotalStock implements MerchantProductControllerInterface.
func (m *merchantProductController) GetProductTotalStock(c *fiber.Ctx) error {
	ctx := c.Context()

	productIDStr := c.Params("product_id")
	productID := conv.StringToUint(productIDStr)

	totalStock, err := m.merchantProductUsecase.GetProductTotalStock(ctx, productID)
	if err != nil {
		log.Errorf("[MerchantProductController] GetProductTotalStock - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get product total stock",
		})
	}

	response := response.ProductTotalStockResponse{
		ProductID:  productID,
		TotalStock: totalStock,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product total stock retrieved successfully",
		"data":    response,
	})
}
