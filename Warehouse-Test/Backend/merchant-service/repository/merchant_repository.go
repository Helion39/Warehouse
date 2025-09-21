package repository

import (
	"context"
	"warehouse-project-go/merchant-service/model"
	"warehouse-project-go/merchant-service/pkg/pagination"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type MerchantRepositoryInterface interface {
	CreateMerchant(ctx context.Context, merchant *model.Merchant) error
	GetMerchantByID(ctx context.Context, id uint) (*model.Merchant, error)
	GetMerchants(ctx context.Context) ([]model.Merchant, error)
	GetMerchantsWithPagination(ctx context.Context, params pagination.PaginationParams) ([]model.Merchant, int64, error)
	GetMerchantsByKeeperID(ctx context.Context, keeperID uint) (*model.Merchant, error)
	GetTotalMerchants(ctx context.Context) (int64, error)
	GetTotalKeepers(ctx context.Context) (int64, error)
	UpdateMerchant(ctx context.Context, merchant *model.Merchant) error
	DeleteMerchant(ctx context.Context, id uint) error
}

type merchantRepository struct {
	db *gorm.DB
}

// CreateMerchant implements MerchantRepositoryInterface.
func (m *merchantRepository) CreateMerchant(ctx context.Context, merchant *model.Merchant) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] CreateMerchant - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		return m.db.WithContext(ctx).Create(merchant).Error
	}
}

// DeleteMerchant implements MerchantRepositoryInterface.
func (m *merchantRepository) DeleteMerchant(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] DeleteMerchant - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		return m.db.WithContext(ctx).Delete(&model.Merchant{}, id).Error
	}
}

// GetMerchantByID implements MerchantRepositoryInterface.
func (m *merchantRepository) GetMerchantByID(ctx context.Context, id uint) (*model.Merchant, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] GetMerchantByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		modelMerchant := model.Merchant{}
		if err := m.db.WithContext(ctx).Select("id, name, address, photo, phone, keeper_id").Preload("MerchantProducts").First(&modelMerchant, id).Error; err != nil {
			log.Errorf("[MerchantRepository] GetMerchantByID - 2: %v", err)
			return nil, err
		}

		return &modelMerchant, nil
	}
}

// GetMerchants implements MerchantRepositoryInterface.
func (m *merchantRepository) GetMerchants(ctx context.Context) ([]model.Merchant, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] GetMerchants - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var modelMerchants []model.Merchant
		if err := m.db.WithContext(ctx).Select("id, name, address, photo, phone, keeper_id").Preload("MerchantProducts").Find(&modelMerchants).Error; err != nil {
			log.Errorf("[MerchantRepository] GetMerchants - 2: %v", err)
			return nil, err
		}

		return modelMerchants, nil
	}
}

// UpdateMerchant implements MerchantRepositoryInterface.
func (m *merchantRepository) UpdateMerchant(ctx context.Context, merchant *model.Merchant) error {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] UpdateMerchant - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		modelMerchant := model.Merchant{}
		if err := m.db.WithContext(ctx).First(&modelMerchant, merchant.ID).Error; err != nil {
			log.Errorf("[MerchantRepository] UpdateMerchant - 2: %v", err)
			return err
		}

		modelMerchant.Name = merchant.Name
		modelMerchant.Address = merchant.Address
		modelMerchant.Photo = merchant.Photo
		modelMerchant.Phone = merchant.Phone
		modelMerchant.KeeperID = merchant.KeeperID

		return m.db.WithContext(ctx).Save(&modelMerchant).Error
	}
}

// GetMerchantsByKeeperID implements MerchantRepositoryInterface.
func (m *merchantRepository) GetMerchantsByKeeperID(ctx context.Context, keeperID uint) (*model.Merchant, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] GetMerchantsByKeeperID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		var modelMerchants model.Merchant
		if err := m.db.WithContext(ctx).Select("id, name, address, photo, phone, keeper_id").Preload("MerchantProducts").Where("keeper_id = ?", keeperID).First(&modelMerchants).Error; err != nil {
			log.Errorf("[MerchantRepository] GetMerchantsByKeeperID - 2: %v", err)
			return nil, err
		}

		return &modelMerchants, nil
	}
}

// GetTotalMerchants implements MerchantRepositoryInterface.
func (m *merchantRepository) GetTotalMerchants(ctx context.Context) (int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] GetTotalMerchants - 1: %v", ctx.Err())
		return 0, ctx.Err()
	default:
		var total int64
		if err := m.db.WithContext(ctx).Model(&model.Merchant{}).Count(&total).Error; err != nil {
			log.Errorf("[MerchantRepository] GetTotalMerchants - 2: %v", err)
			return 0, err
		}

		return total, nil
	}
}

// GetTotalKeepers implements MerchantRepositoryInterface.
func (m *merchantRepository) GetTotalKeepers(ctx context.Context) (int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] GetTotalKeepers - 1: %v", ctx.Err())
		return 0, ctx.Err()
	default:
		var total int64
		if err := m.db.WithContext(ctx).Model(&model.Merchant{}).Distinct("keeper_id").Count(&total).Error; err != nil {
			log.Errorf("[MerchantRepository] GetTotalKeepers - 2: %v", err)
			return 0, err
		}

		return total, nil
	}
}

// GetMerchantsWithPagination implements MerchantRepositoryInterface.
func (m *merchantRepository) GetMerchantsWithPagination(ctx context.Context, params pagination.PaginationParams) ([]model.Merchant, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[MerchantRepository] GetMerchantsWithPagination - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
		var modelMerchants []model.Merchant
		var totalRecords int64

		// Hitung total records
		query := m.db.WithContext(ctx).Model(&model.Merchant{})

		if err := query.Count(&totalRecords).Error; err != nil {
			log.Errorf("[MerchantRepository] GetMerchantsWithPagination - 2: %v", err)
			return nil, 0, err
		}

		// Query data dengan pagination
		offset := pagination.GetOffset(params.Page, params.Limit)
		query = m.db.WithContext(ctx).Select("id, name, address, photo, phone, keeper_id").Preload("MerchantProducts")

		// Tambahkan search jika ada
		if params.Search != "" {
			query = query.Where("name ILIKE ? OR address ILIKE ? OR phone ILIKE ?",
				"%"+params.Search+"%", "%"+params.Search+"%", "%"+params.Search+"%")
		}

		// Tambahkan sorting
		if params.SortBy != "" {
			query = query.Order(params.SortBy + " " + params.SortOrder)
		}

		if err := query.Offset(offset).Limit(params.Limit).Find(&modelMerchants).Error; err != nil {
			log.Errorf("[MerchantRepository] GetMerchantsWithPagination - 3: %v", err)
			return nil, 0, err
		}

		return modelMerchants, totalRecords, nil
	}
}

func NewMerchantRepository(db *gorm.DB) MerchantRepositoryInterface {
	return &merchantRepository{db: db}
}
