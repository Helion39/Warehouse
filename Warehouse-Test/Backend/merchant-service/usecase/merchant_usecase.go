package usecase

import (
	"context"
	"warehouse-project-go/merchant-service/model"
	"warehouse-project-go/merchant-service/pkg/httpclient"
	"warehouse-project-go/merchant-service/pkg/pagination"
	"warehouse-project-go/merchant-service/repository"

	"github.com/gofiber/fiber/v2/log"
)

type MerchantUsecaseInterface interface {
	CreateMerchant(ctx context.Context, merchant *model.Merchant) error
	GetMerchantByID(ctx context.Context, id uint) (*model.Merchant, error)
	GetMerchants(ctx context.Context) ([]model.Merchant, error)
	GetMerchantsWithPagination(ctx context.Context, params pagination.PaginationParams) ([]model.Merchant, pagination.PaginationResponse, error)
	GetMerchantsByKeeperID(ctx context.Context, keeperID uint) (*model.Merchant, []httpclient.ProductResponse, []httpclient.WarehouseResponse, error)
	GetKeeperNames(ctx context.Context, merchants []model.Merchant) map[uint]string
	GetManagerStats(ctx context.Context) (int64, int64, error)
	UpdateMerchant(ctx context.Context, merchant *model.Merchant) error
	DeleteMerchant(ctx context.Context, id uint) error
}

type merchantUsecase struct {
	merchantRepository repository.MerchantRepositoryInterface
	userClient         httpclient.UserClientInterface
	productClient      httpclient.ProductClientInterface
	warehouseClient    httpclient.WarehouseClientInterface
}

// CreateMerchant implements MerchantUsecaseInterface.
func (m *merchantUsecase) CreateMerchant(ctx context.Context, merchant *model.Merchant) error {
	return m.merchantRepository.CreateMerchant(ctx, merchant)
}

// DeleteMerchant implements MerchantUsecaseInterface.
func (m *merchantUsecase) DeleteMerchant(ctx context.Context, id uint) error {
	return m.merchantRepository.DeleteMerchant(ctx, id)
}

// GetMerchantByID implements MerchantUsecaseInterface.
func (m *merchantUsecase) GetMerchantByID(ctx context.Context, id uint) (*model.Merchant, error) {
	return m.merchantRepository.GetMerchantByID(ctx, id)
}

// GetMerchants implements MerchantUsecaseInterface.
func (m *merchantUsecase) GetMerchants(ctx context.Context) ([]model.Merchant, error) {
	return m.merchantRepository.GetMerchants(ctx)
}

// GetMerchantsWithPagination implements MerchantUsecaseInterface.
func (m *merchantUsecase) GetMerchantsWithPagination(ctx context.Context, params pagination.PaginationParams) ([]model.Merchant, pagination.PaginationResponse, error) {
	// Validasi dan set default values
	pagination.ValidateAndSetDefaults(&params)

	// Panggil repository
	merchants, totalRecords, err := m.merchantRepository.GetMerchantsWithPagination(ctx, params)
	if err != nil {
		return nil, pagination.PaginationResponse{}, err
	}

	// Hitung pagination response
	paginationResp := pagination.CalculatePagination(params.Page, params.Limit, totalRecords)

	return merchants, paginationResp, nil
}

// GetKeeperNames mengambil nama keeper untuk multiple merchants
func (m *merchantUsecase) GetKeeperNames(ctx context.Context, merchants []model.Merchant) map[uint]string {
	keeperNames := make(map[uint]string)

	// Kumpulkan unique keeper IDs
	keeperIDs := make(map[uint]bool)
	for _, merchant := range merchants {
		if merchant.KeeperID > 0 {
			keeperIDs[merchant.KeeperID] = true
		}
	}

	// Convert ke slice
	var uniqueKeeperIDs []uint
	for keeperID := range keeperIDs {
		uniqueKeeperIDs = append(uniqueKeeperIDs, keeperID)
	}

	// Ambil data keeper dari user-service
	if len(uniqueKeeperIDs) > 0 {
		users, err := m.userClient.GetUsersByIDs(ctx, uniqueKeeperIDs)
		if err != nil {
			// Log error tapi lanjutkan tanpa nama keeper
			return keeperNames
		}

		// Map user ID ke nama
		for _, user := range users {
			keeperNames[user.ID] = user.Name
		}
	}

	return keeperNames
}

// GetMerchantsByKeeperID implements MerchantUsecaseInterface.
func (m *merchantUsecase) GetMerchantsByKeeperID(ctx context.Context, keeperID uint) (*model.Merchant, []httpclient.ProductResponse, []httpclient.WarehouseResponse, error) {
	merchant, err := m.merchantRepository.GetMerchantsByKeeperID(ctx, keeperID)
	if err != nil {
		log.Errorf("[MerchantUsecase] GetMerchantsByKeeperID - 1: %v", err)
		return nil, nil, nil, err
	}

	var products []httpclient.ProductResponse
	var warehouses []httpclient.WarehouseResponse
	if len(merchant.MerchantProducts) > 0 {
		var productIDs []uint
		var warehouseIDs []uint
		for _, mp := range merchant.MerchantProducts {
			productIDs = append(productIDs, mp.ProductID)
			warehouseIDs = append(warehouseIDs, mp.WarehouseID)
		}

		// Ambil data products dari product-service
		products, err = m.productClient.GetProductsByIDs(ctx, productIDs)
		if err != nil {
			// Log error tapi jangan return error, karena merchant product data sudah valid
			log.Warnf("[MerchantUsecase] GetMerchantsByKeeperID - Failed to get products: %v", err)
		} else {
			log.Infof("[MerchantUsecase] GetMerchantsByKeeperID - Successfully retrieved %d products", len(products))
		}

		// Ambil data warehouses dari warehouse-service
		warehouses, err = m.warehouseClient.GetWarehousesByIDs(ctx, warehouseIDs)
		if err != nil {
			// Log error tapi jangan return error, karena merchant product data sudah valid
			log.Warnf("[MerchantUsecase] GetMerchantsByKeeperID - Failed to get warehouses: %v", err)
		} else {
			log.Infof("[MerchantUsecase] GetMerchantsByKeeperID - Successfully retrieved %d warehouses", len(warehouses))
		}
	}

	return merchant, products, warehouses, nil
}

// GetManagerStats implements MerchantUsecaseInterface.
func (m *merchantUsecase) GetManagerStats(ctx context.Context) (int64, int64, error) {
	// Get total merchants
	totalMerchants, err := m.merchantRepository.GetTotalMerchants(ctx)
	if err != nil {
		return 0, 0, err
	}

	// Get total keepers (unique keeper IDs)
	totalKeepers, err := m.merchantRepository.GetTotalKeepers(ctx)
	if err != nil {
		return 0, 0, err
	}

	return totalMerchants, totalKeepers, nil
}

// UpdateMerchant implements MerchantUsecaseInterface.
func (m *merchantUsecase) UpdateMerchant(ctx context.Context, merchant *model.Merchant) error {
	return m.merchantRepository.UpdateMerchant(ctx, merchant)
}

func NewMerchantUsecase(merchantRepository repository.MerchantRepositoryInterface, userClient httpclient.UserClientInterface, productClient httpclient.ProductClientInterface, warehouseClient httpclient.WarehouseClientInterface) MerchantUsecaseInterface {
	return &merchantUsecase{
		merchantRepository: merchantRepository,
		userClient:         userClient,
		productClient:      productClient,
		warehouseClient:    warehouseClient,
	}
}
