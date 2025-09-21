package controller

import (
	"strconv"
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

type MerchantControllerInterface interface {
	CreateMerchant(ctx *fiber.Ctx) error
	GetMerchantByID(ctx *fiber.Ctx) error
	GetMerchants(ctx *fiber.Ctx) error
	GetMerchantStats(ctx *fiber.Ctx) error
	UpdateMerchant(ctx *fiber.Ctx) error
	DeleteMerchant(ctx *fiber.Ctx) error
}

type merchantController struct {
	merchantUsecase usecase.MerchantUsecaseInterface
}

// CreateMerchant implements MerchantControllerInterface.
func (m *merchantController) CreateMerchant(ctx *fiber.Ctx) error {
	req := request.MerchantCreateRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		log.Errorf("[MerchantController] CreateMerchant - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[MerchantController] CreateMerchant - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Validation error",
			"error":   err.Error(),
		})
	}

	merchant := model.Merchant{
		Name:     req.Name,
		Address:  req.Address,
		Photo:    req.Photo,
		Phone:    req.Phone,
		KeeperID: req.KeeperID,
	}

	if err := m.merchantUsecase.CreateMerchant(ctx.Context(), &merchant); err != nil {
		log.Errorf("[MerchantController] CreateMerchant - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create merchant",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Merchant created successfully",
	})
}

// DeleteMerchant implements MerchantControllerInterface.
func (m *merchantController) DeleteMerchant(ctx *fiber.Ctx) error {
	idStr := ctx.Params("id")
	id := conv.StringToUint(idStr)

	if err := m.merchantUsecase.DeleteMerchant(ctx.Context(), id); err != nil {
		log.Errorf("[MerchantController] DeleteMerchant - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete merchant",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant deleted successfully",
	})
}

// GetMerchantByID implements MerchantControllerInterface.
func (m *merchantController) GetMerchantByID(ctx *fiber.Ctx) error {
	idStr := ctx.Params("id")
	id := conv.StringToUint(idStr)

	merchant, err := m.merchantUsecase.GetMerchantByID(ctx.Context(), id)
	if err != nil {
		log.Errorf("[MerchantController] GetMerchantByID - 1: %v", err)
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Merchant not found",
			"error":   err.Error(),
		})
	}

	// Ambil nama keeper
	var keeperName string
	if merchant.KeeperID > 0 {
		keeper := m.merchantUsecase.GetKeeperNames(ctx.Context(), []model.Merchant{*merchant})
		if len(keeper) > 0 {
			keeperName = keeper[merchant.KeeperID]
		}
	}

	resp := response.MerchantResponse{
		ID:           merchant.ID,
		Name:         merchant.Name,
		Address:      merchant.Address,
		Photo:        merchant.Photo,
		Phone:        merchant.Phone,
		KeeperID:     merchant.KeeperID,
		KeeperName:   keeperName,
		ProductCount: len(merchant.MerchantProducts),
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant fetched successfully",
		"data":    resp,
	})
}

// GetMerchants implements MerchantControllerInterface.
func (m *merchantController) GetMerchants(ctx *fiber.Ctx) error {
	// Parse query parameters untuk pagination
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	search := ctx.Query("search", "")
	sortBy := ctx.Query("sort_by", "created_at")
	sortOrder := ctx.Query("sort_order", "desc")
	keeperIDStr := ctx.Query("keeper_id", "")

	// Buat pagination params
	params := pagination.PaginationParams{
		Page:      page,
		Limit:     limit,
		Search:    search,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	// Jika ada keeper_id, filter berdasarkan keeper
	if keeperIDStr != "" {
		keeperID := conv.StringToUint(keeperIDStr)
		productMap := make(map[uint]*httpclient.ProductResponse)
		warehouseMap := make(map[uint]*httpclient.WarehouseResponse)
		merchants, products, warehouses, err := m.merchantUsecase.GetMerchantsByKeeperID(ctx.Context(), keeperID)
		if err != nil {
			log.Errorf("[MerchantController] GetMerchants - 1: %v", err)
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to get merchants by keeper",
				"error":   err.Error(),
			})
		}

		if merchants.ID == 0 {
			return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
				"message": "No merchants found for this keeper",
				"data":    response.MerchantResponse{},
			})
		}

		// Ambil nama keeper untuk semua merchants
		keeperNames := m.merchantUsecase.GetKeeperNames(ctx.Context(), []model.Merchant{*merchants})

		// Convert ke response
		merchantResponses := response.MerchantWithProductsResponse{
			ID:         merchants.ID,
			Name:       merchants.Name,
			Address:    merchants.Address,
			Photo:      merchants.Photo,
			Phone:      merchants.Phone,
			KeeperID:   merchants.KeeperID,
			KeeperName: keeperNames[merchants.KeeperID],
		}

		if len(merchants.MerchantProducts) > 0 {
			for i := range products {
				productMap[products[i].ID] = &products[i]
			}
			for i := range warehouses {
				warehouseMap[warehouses[i].ID] = &warehouses[i]
			}

			// Combine merchant product data with product and warehouse data
			for _, mp := range merchants.MerchantProducts {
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

				merchantResponses.MerchantProducts = append(merchantResponses.MerchantProducts, productResponse)
			}
		}

		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Merchants fetched successfully",
			"data":    merchantResponses,
		})
	}

	// Panggil usecase dengan pagination (untuk semua merchants)
	merchants, paginationResp, err := m.merchantUsecase.GetMerchantsWithPagination(ctx.Context(), params)
	if err != nil {
		log.Errorf("[MerchantController] GetMerchants - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get merchants",
			"error":   err.Error(),
		})
	}

	if len(merchants) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message":    "No merchants found",
			"data":       []response.MerchantResponse{},
			"pagination": paginationResp,
		})
	}

	// Ambil nama keeper untuk semua merchants
	keeperNames := m.merchantUsecase.GetKeeperNames(ctx.Context(), merchants)

	// Convert ke response
	var merchantResponses []response.MerchantResponse
	for _, merchant := range merchants {
		resp := response.MerchantResponse{
			ID:           merchant.ID,
			Name:         merchant.Name,
			Address:      merchant.Address,
			Photo:        merchant.Photo,
			Phone:        merchant.Phone,
			KeeperID:     merchant.KeeperID,
			KeeperName:   keeperNames[merchant.KeeperID],
			ProductCount: len(merchant.MerchantProducts),
		}
		merchantResponses = append(merchantResponses, resp)
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":    "Merchants fetched successfully",
		"data":       merchantResponses,
		"pagination": paginationResp,
	})
}

// UpdateMerchant implements MerchantControllerInterface.
func (m *merchantController) UpdateMerchant(ctx *fiber.Ctx) error {
	idStr := ctx.Params("id")
	id := conv.StringToUint(idStr)

	req := request.MerchantCreateRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		log.Errorf("[MerchantController] UpdateMerchant - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[MerchantController] UpdateMerchant - 2: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Validation error",
			"error":   err.Error(),
		})
	}

	merchant := model.Merchant{
		ID:       id,
		Name:     req.Name,
		Address:  req.Address,
		Photo:    req.Photo,
		Phone:    req.Phone,
		KeeperID: req.KeeperID,
	}

	if err := m.merchantUsecase.UpdateMerchant(ctx.Context(), &merchant); err != nil {
		log.Errorf("[MerchantController] UpdateMerchant - 3: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update merchant",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant updated successfully",
	})
}

// GetMerchantStats implements MerchantControllerInterface.
func (m *merchantController) GetMerchantStats(ctx *fiber.Ctx) error {
	totalMerchants, totalKeepers, err := m.merchantUsecase.GetManagerStats(ctx.Context())
	if err != nil {
		log.Errorf("[MerchantController] GetMerchantStats - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get merchant stats",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Merchant stats fetched successfully",
		"data": fiber.Map{
			"total_merchants": totalMerchants,
			"total_keepers":   totalKeepers,
		},
	})
}

func NewMerchantController(merchantUsecase usecase.MerchantUsecaseInterface) MerchantControllerInterface {
	return &merchantController{merchantUsecase: merchantUsecase}
}
