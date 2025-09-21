package usecase

import (
	"context"
	"warehouse-project-go/user-service/model"
	"warehouse-project-go/user-service/repository"
)

// RoleUsecaseInterface mendefinisikan contract untuk business logic role
// dengan context untuk timeout, cancellation, dan observability
type RoleUsecaseInterface interface {
	CreateRole(ctx context.Context, role model.Role) error
	GetRoleById(ctx context.Context, id string) (*model.Role, error)
	GetAllRoles(ctx context.Context) ([]model.Role, error)
	UpdateRole(ctx context.Context, role model.Role) error
	DeleteRole(ctx context.Context, id string) error
}

type roleUsecase struct {
	roleRepo repository.RoleRepositoryInterface
}

// CreateRole implements RoleUsecaseInterface.
// Method ini menangani business logic untuk membuat role baru
// dengan context propagation ke repository layer
func (r *roleUsecase) CreateRole(ctx context.Context, role model.Role) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Proceed with business logic
	}

	return r.roleRepo.CreateRole(ctx, role)
}

// DeleteRole implements RoleUsecaseInterface.
// Method ini menangani business logic untuk menghapus role
// dengan context propagation ke repository layer
func (r *roleUsecase) DeleteRole(ctx context.Context, id string) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Proceed with business logic
	}

	return r.roleRepo.DeleteRole(ctx, id)
}

// GetAllRoles implements RoleUsecaseInterface.
// Method ini menangani business logic untuk mengambil semua role
// dengan context propagation ke repository layer
func (r *roleUsecase) GetAllRoles(ctx context.Context) ([]model.Role, error) {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// Proceed with business logic
	}

	return r.roleRepo.GetAllRoles(ctx)
}

// GetRoleById implements RoleUsecaseInterface.
// Method ini menangani business logic untuk mengambil role berdasarkan ID
// dengan context propagation ke repository layer
func (r *roleUsecase) GetRoleById(ctx context.Context, id string) (*model.Role, error) {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// Proceed with business logic
	}

	return r.roleRepo.GetRoleById(ctx, id)
}

// UpdateRole implements RoleUsecaseInterface.
// Method ini menangani business logic untuk mengupdate role
// dengan context propagation ke repository layer
func (r *roleUsecase) UpdateRole(ctx context.Context, role model.Role) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Proceed with business logic
	}

	return r.roleRepo.UpdateRole(ctx, role)
}

func NewRoleUsecase(roleRepo repository.RoleRepositoryInterface) RoleUsecaseInterface {
	return &roleUsecase{roleRepo: roleRepo}
}
