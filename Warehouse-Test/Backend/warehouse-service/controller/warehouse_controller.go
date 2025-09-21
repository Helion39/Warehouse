package controller

import (
	"warehouse-project-go/warehouse-service/controller/request"
	"warehouse-project-go/warehouse-service/controller/response"
	"warehouse-project-go/warehouse-service/model"
	"warehouse-project-go/warehouse-service/pkg/conv"
	"warehouse-project-go/warehouse-service/pkg/httpclient"
	"warehouse-project-go/warehouse-service/pkg/pagination"
	"warehouse-project-go/warehouse-service/pkg/validator"
	"warehouse-project-go/warehouse-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type WarehouseControllerInterface interface {
	GetAllWarehouses(c *fiber.Ctx) error
	GetWarehouseByID(c *fiber.Ctx) error
	CreateWarehouse(c *fiber.Ctx) error
	UpdateWarehouse(c *fiber.Ctx) error
	DeleteWarehouse(c *fiber.Ctx) error

	DetailWarehouse(c *fiber.Ctx) error
	DetailWarehouseProductByID(c *fiber.Ctx) error
	GetWarehouseProductByProductID(c *fiber.Ctx) error
	CreateWarehouseProduct(c *fiber.Ctx) error
	UpdateWarehouseProduct(c *fiber.Ctx) error
	DeleteWarehouseProduct(c *fiber.Ctx) error
	DeleteAllProductWarehouseProducts(c *fiber.Ctx) error
	GetWarehouseProductByWarehouseAndProduct(c *fiber.Ctx) error

	GetProductTotalStock(c *fiber.Ctx) error
}

type WarehouseController struct {
	warehouseUsecase usecase.WarehouseUsecaseInterface
}

// GetWarehouseProductByWarehouseAndProduct implements WarehouseControllerInterface.
func (w *WarehouseController) GetWarehouseProductByWarehouseAndProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	warehouseIDStr := c.Params("id")
	warehouseID := conv.StringToUint(warehouseIDStr)

	productIDStr := c.Params("product_id")
	productID := conv.StringToUint(productIDStr)

	warehouseProduct, err := w.warehouseUsecase.GetWarehouseProductByWarehouseAndProduct(ctx, warehouseID, productID)
	if err != nil {
		log.Errorf("[WarehouseController] GetWarehouseProductByWarehouseAndProduct - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get warehouse product",
		})
	}

	warehouseProductResponse := response.WarehouseProductResponse{
		ID:          warehouseProduct.ID,
		ProductID:   warehouseProduct.ProductID,
		Stock:       warehouseProduct.Stock,
		WarehouseID: warehouseProduct.WarehouseID,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse product retrieved successfully",
		"data":    warehouseProductResponse,
	})
}

// GetWarehouseProductByProductID implements WarehouseControllerInterface.
func (w *WarehouseController) GetWarehouseProductByProductID(c *fiber.Ctx) error {
	ctx := c.Context()

	productIDStr := c.Params("product_id")
	productID := conv.StringToUint(productIDStr)

	warehouseProduct, err := w.warehouseUsecase.GetWarehouseProductByProductID(ctx, productID)
	if err != nil {
		log.Errorf("[WarehouseController] GetWarehouseProductByProductID - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get warehouse product",
		})
	}

	warehouseResponse := []response.WarehouseResponse{}
	for _, wp := range warehouseProduct {
		warehouseResponse = append(warehouseResponse, response.WarehouseResponse{
			ID:   wp.Warehouse.ID,
			Name: wp.Warehouse.Name,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse product retrieved successfully",
		"data":    warehouseResponse,
	})
}

// DeleteWarehouseProduct implements WarehouseControllerInterface.
func (w *WarehouseController) DeleteWarehouseProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("product_id")
	id := conv.StringToUint(idStr)

	if err := w.warehouseUsecase.DeleteWarehouseProduct(ctx, id); err != nil {
		log.Errorf("[WarehouseController] DeleteWarehouseProduct - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse product deleted successfully",
	})
}

// DeleteAllProductWarehouseProducts implements WarehouseControllerInterface.
func (w *WarehouseController) DeleteAllProductWarehouseProducts(c *fiber.Ctx) error {
	ctx := c.Context()

	productIDStr := c.Params("product_id")
	productID := conv.StringToUint(productIDStr)

	if err := w.warehouseUsecase.DeleteAllProductWarehouseProducts(ctx, productID); err != nil {
		log.Errorf("[WarehouseController] DeleteAllProductWarehouseProducts - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete all warehouse products for product",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "All warehouse products for product deleted successfully",
	})
}

// UpdateWarehouseProduct implements WarehouseControllerInterface.
func (w *WarehouseController) UpdateWarehouseProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	var req request.CreateWarehouseProductRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[WarehouseController] UpdateWarehouseProduct - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[WarehouseController] UpdateWarehouseProduct - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	warehouseID := c.Params("id")
	warehouseIDUint := conv.StringToUint(warehouseID)

	productID := c.Params("product_id")
	productIDUint := conv.StringToUint(productID)

	warehouseProduct := &model.WarehouseProduct{
		ID:          productIDUint,
		ProductID:   req.ProductID,
		Stock:       req.Stock,
		WarehouseID: warehouseIDUint,
	}

	if err := w.warehouseUsecase.UpdateWarehouseProduct(ctx, warehouseProduct); err != nil {
		log.Errorf("[WarehouseController] UpdateWarehouseProduct - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update warehouse product",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse product updated successfully",
	})
}

// CreateWarehouseProduct implements WarehouseControllerInterface.
func (w *WarehouseController) CreateWarehouseProduct(c *fiber.Ctx) error {
	ctx := c.Context()

	var req request.CreateWarehouseProductRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[WarehouseController] CreateWarehouseProduct - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[WarehouseController] CreateWarehouseProduct - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	warehouseID := c.Params("id")
	warehouseIDUint := conv.StringToUint(warehouseID)

	warehouseProduct := &model.WarehouseProduct{
		ProductID:   req.ProductID,
		Stock:       req.Stock,
		WarehouseID: warehouseIDUint,
	}

	if err := w.warehouseUsecase.CreateWarehouseProduct(ctx, warehouseProduct); err != nil {
		log.Errorf("[WarehouseController] CreateWarehouseProduct - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create warehouse product",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Warehouse product created successfully",
	})
}

// DetailWarehouseProductByID implements WarehouseControllerInterface.
func (w *WarehouseController) DetailWarehouseProductByID(c *fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("product_id")
	id := conv.StringToUint(idStr)

	warehouseProduct, product, err := w.warehouseUsecase.DetailWarehouseProductByID(ctx, id)
	if err != nil {
		log.Errorf("[WarehouseController] DetailWarehouseProductByID - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get warehouse product",
		})
	}

	warehouseProductResponse := response.DetailWarehouseProductByIDResponse{
		ID:             warehouseProduct.ID,
		ProductID:      warehouseProduct.ProductID,
		ProductName:    product.Name,
		ProductPhoto:   product.Thumbnail,
		ProductPrice:   int(product.Price),
		Stock:          warehouseProduct.Stock,
		WarehouseName:  warehouseProduct.Warehouse.Name,
		WarehousePhoto: warehouseProduct.Warehouse.Photo,
		WarehousePhone: warehouseProduct.Warehouse.Phone,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse product retrieved successfully",
		"data":    warehouseProductResponse,
	})
}

// DetailWarehouse implements WarehouseControllerInterface.
func (w *WarehouseController) DetailWarehouse(c *fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id := conv.StringToUint(idStr)

	warehouse, products, err := w.warehouseUsecase.DetailWarehouseWithProducts(ctx, id)
	if err != nil {
		log.Errorf("[WarehouseController] DetailWarehouse - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get warehouse",
		})
	}

	warehouseResponse := response.DetailWarehouseResponse{
		ID:      warehouse.ID,
		Name:    warehouse.Name,
		Address: warehouse.Address,
		Photo:   warehouse.Photo,
		Phone:   warehouse.Phone,
	}

	// Buat map untuk quick lookup products
	productMap := make(map[uint]*httpclient.ProductResponse)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// Populate warehouse products dengan data product yang lengkap
	for _, wp := range warehouse.WarehouseProducts {
		warehouseProduct := response.WarehouseProduct{
			ID:        wp.ID,
			ProductID: wp.ProductID,
			Stock:     wp.Stock,
		}

		// Jika ada data product, isi dengan data yang lengkap
		if product, exists := productMap[wp.ProductID]; exists {
			warehouseProduct.ProductName = product.Name
			warehouseProduct.ProductPhoto = product.Thumbnail
			warehouseProduct.ProductPrice = int(product.Price)
			warehouseProduct.ProductCategory = product.Category.Name
			warehouseProduct.ProductCategoryPhoto = product.Category.Photo
			warehouseProduct.ProductAbout = product.About
			// ProductCategory bisa diisi nanti jika diperlukan
		}

		warehouseResponse.WarehouseProduct = append(warehouseResponse.WarehouseProduct, warehouseProduct)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse retrieved successfully",
		"data":    warehouseResponse,
	})
}

// DeleteWarehouse implements WarehouseControllerInterface.
func (w *WarehouseController) DeleteWarehouse(c *fiber.Ctx) error {
	ctx := c.Context()

	idStr := c.Params("id")
	id := conv.StringToUint(idStr)

	if err := w.warehouseUsecase.DeleteWarehouse(ctx, id); err != nil {
		log.Errorf("[WarehouseController] DeleteWarehouse - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete warehouse",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse deleted successfully",
	})
}

// UpdateWarehouse implements WarehouseControllerInterface.
func (w *WarehouseController) UpdateWarehouse(c *fiber.Ctx) error {
	ctx := c.Context()

	var req request.CreateWarehouseRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[WarehouseController] UpdateWarehouse - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[WarehouseController] UpdateWarehouse - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	idStr := c.Params("id")
	id := conv.StringToUint(idStr)

	warehouse := &model.Warehouse{
		ID:      id,
		Name:    req.Name,
		Address: req.Address,
		Photo:   req.Photo,
		Phone:   req.Phone,
	}

	if err := w.warehouseUsecase.UpdateWarehouse(ctx, warehouse); err != nil {
		log.Errorf("[WarehouseController] UpdateWarehouse - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update warehouse",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse updated successfully",
	})
}

// CreateWarehouse implements WarehouseControllerInterface.
func (w *WarehouseController) CreateWarehouse(c *fiber.Ctx) error {
	ctx := c.Context()

	var req request.CreateWarehouseRequest
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[WarehouseController] CreateWarehouse - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[WarehouseController] CreateWarehouse - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	warehouse := &model.Warehouse{
		Name:    req.Name,
		Address: req.Address,
		Photo:   req.Photo,
		Phone:   req.Phone,
	}

	if err := w.warehouseUsecase.CreateWarehouse(ctx, warehouse); err != nil {
		log.Errorf("[WarehouseController] CreateWarehouse - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create warehouse",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Warehouse created successfully",
		"data":    warehouse,
	})
}

// GetWarehouseByID implements WarehouseControllerInterface.
func (w *WarehouseController) GetWarehouseByID(c *fiber.Ctx) error {
	ctx := c.Context()

	id := c.Params("id")
	warehouseID := conv.StringToUint(id)

	warehouse, err := w.warehouseUsecase.GetWarehouseByID(ctx, warehouseID)
	if err != nil {
		log.Errorf("[WarehouseController] GetWarehouseByID - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get warehouse",
		})
	}

	warehouseResponse := response.WarehouseResponse{
		ID:           warehouse.ID,
		Name:         warehouse.Name,
		Address:      warehouse.Address,
		Photo:        warehouse.Photo,
		Phone:        warehouse.Phone,
		CountProduct: len(warehouse.WarehouseProducts),
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Warehouse retrieved successfully",
		"data":    warehouseResponse,
	})
}

// GetAllWarehouses implements WarehouseControllerInterface.
func (w *WarehouseController) GetAllWarehouses(c *fiber.Ctx) error {
	ctx := c.Context()

	// Parse query parameters
	var req request.GetAllWarehousesRequest
	if err := c.QueryParser(&req); err != nil {
		log.Errorf("[WarehouseController] GetAllWarehouses - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[WarehouseController] GetAllWarehouses - 2: %v", err)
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

	// Get warehouses from usecase
	warehouses, totalRecords, err := w.warehouseUsecase.GetAllWarehouses(ctx, req.Page, req.Limit, req.Search, req.SortBy, req.SortOrder)
	if err != nil {
		log.Errorf("[WarehouseController] GetAllWarehouses - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get warehouses",
		})
	}

	// Convert to response
	var warehouseResponses []response.WarehouseResponse
	for _, warehouse := range warehouses {
		warehouseResponses = append(warehouseResponses, response.WarehouseResponse{
			ID:           warehouse.ID,
			Name:         warehouse.Name,
			Address:      warehouse.Address,
			Photo:        warehouse.Photo,
			Phone:        warehouse.Phone,
			CountProduct: len(warehouse.WarehouseProducts),
		})
	}

	// Calculate pagination info using utility
	paginationInfo := pagination.CalculatePagination(req.Page, req.Limit, totalRecords)

	// Create final response
	response := response.GetAllWarehousesResponse{
		Warehouses: warehouseResponses,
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
		"message": "Warehouses retrieved successfully",
		"data":    response,
	})
}

// GetProductTotalStock implements WarehouseControllerInterface.
func (w *WarehouseController) GetProductTotalStock(c *fiber.Ctx) error {
	ctx := c.Context()

	productIDStr := c.Params("product_id")
	productID := conv.StringToUint(productIDStr)

	totalStock, err := w.warehouseUsecase.GetProductTotalStock(ctx, productID)
	if err != nil {
		log.Errorf("[WarehouseController] GetProductTotalStock - 1: %v", err)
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

func NewWarehouseController(warehouseUsecase usecase.WarehouseUsecaseInterface) WarehouseControllerInterface {
	return &WarehouseController{warehouseUsecase: warehouseUsecase}
}
