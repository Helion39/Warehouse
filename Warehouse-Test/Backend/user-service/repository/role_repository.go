package repository

import (
	"context"
	"errors"
	"warehouse-project-go/user-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

// RoleRepositoryInterface mendefinisikan contract untuk operasi database role
// dengan context untuk timeout, cancellation, dan observability
type RoleRepositoryInterface interface {
	CreateRole(ctx context.Context, role model.Role) error
	GetRoleById(ctx context.Context, id string) (*model.Role, error)
	GetAllRoles(ctx context.Context) ([]model.Role, error)
	UpdateRole(ctx context.Context, role model.Role) error
	DeleteRole(ctx context.Context, id string) error
}

type roleRepository struct {
	db *gorm.DB
}

// CreateRole implements RoleRepositoryInterface.
// Method ini membuat role baru dengan context untuk timeout dan cancellation
func (r *roleRepository) CreateRole(ctx context.Context, role model.Role) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	return r.db.WithContext(ctx).Create(&role).Error
}

// DeleteRole implements RoleRepositoryInterface.
// Method ini menghapus role dengan validasi dan context untuk timeout
func (r *roleRepository) DeleteRole(ctx context.Context, id string) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelRole := model.Role{}

	if err := r.db.WithContext(ctx).Where("id = ?", id).Preload("Users").First(&modelRole).Error; err != nil {
		log.Errorf("[RoleRepository-1] Delete: %v", err)
		return err
	}

	if len(modelRole.Users) > 0 {
		err := errors.New("400")
		log.Infof("[RoleRepository-2] Delete: Role is associated with users")
		return err
	}

	if err := r.db.WithContext(ctx).Delete(&modelRole).Error; err != nil {
		log.Errorf("[RoleRepository-3] Delete: %v", err)
		return err
	}

	return nil
}

// GetAllRoles implements RoleRepositoryInterface.
// Method ini mengambil semua role dengan preload users dan context untuk timeout
func (r *roleRepository) GetAllRoles(ctx context.Context) ([]model.Role, error) {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	modelRoles := []model.Role{}
	err := r.db.WithContext(ctx).Preload("Users").Find(&modelRoles).Error
	if err != nil {
		log.Errorf("[RoleRepository - 1] GetAllRoles: %v", err)
		return nil, err
	}
	return modelRoles, nil
}

// GetRoleById implements RoleRepositoryInterface.
// Method ini mengambil role berdasarkan ID dengan context untuk timeout
func (r *roleRepository) GetRoleById(ctx context.Context, id string) (*model.Role, error) {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	modelRole := model.Role{}
	err := r.db.WithContext(ctx).First(&modelRole, id).Error
	if err != nil {
		log.Errorf("[RoleRepository - 2] GetRoleById: %v", err)
		return nil, err
	}
	return &modelRole, nil
}

// UpdateRole implements RoleRepositoryInterface.
// Method ini mengupdate role dengan context untuk timeout dan cancellation
func (r *roleRepository) UpdateRole(ctx context.Context, role model.Role) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelRole := model.Role{}

	if err := r.db.WithContext(ctx).Where("id = ?", role.ID).First(&modelRole).Error; err != nil {
		log.Errorf("[RoleRepository-1] Update: %v", err)
		return err
	}

	modelRole.Name = role.Name
	if err := r.db.WithContext(ctx).Save(modelRole).Error; err != nil {
		log.Errorf("[RoleRepository-3] Update: %v", err)
		return err
	}

	return nil
}

func NewRoleRepository(db *gorm.DB) RoleRepositoryInterface {
	return &roleRepository{db: db}
}
