package usecase

import (
	"context"
	"fmt"
	"warehouse-project-go/user-service/model"
	"warehouse-project-go/user-service/pkg/conv"
	"warehouse-project-go/user-service/repository"
	"warehouse-project-go/user-service/service"

	"github.com/gofiber/fiber/v2/log"
)

// UserUsecaseInterface interface untuk user business logic
type UserUsecaseInterface interface {
	CreateUser(ctx context.Context, user model.User) error
	GetAllUsers(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.User, int64, error)
	GetUserByID(ctx context.Context, id uint) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	UpdateUser(ctx context.Context, user model.User) error
	DeleteUser(ctx context.Context, id uint) error

	GetUserByRoleName(ctx context.Context, roleName string) ([]model.User, error)

	AssignUserToRole(ctx context.Context, userID uint, roleID uint) error
	EditAssignUserToRole(ctx context.Context, assignRoleID uint, userID uint, roleID uint) error
	GetUserRoleByID(ctx context.Context, assignRoleID uint) (*model.UserRole, error)
	GetAllUserRoles(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserRole, int64, error)
}

// userUsecase implementasi user business logic
type userUsecase struct {
	userRepo        repository.UserRepositoryInterface
	rabbitMQService service.RabbitMQServiceInterface
}

// GetUserByRoleName implements UserUsecaseInterface.
func (u *userUsecase) GetUserByRoleName(ctx context.Context, roleName string) ([]model.User, error) {
	return u.userRepo.GetUserByRoleName(ctx, roleName)
}

// GetAllUserRoles implements UserUsecaseInterface.
func (u *userUsecase) GetAllUserRoles(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserRole, int64, error) {
	return u.userRepo.GetAllUserRoles(ctx, page, limit, search, sortBy, sortOrder)
}

// GetUserRoleByID implements UserUsecaseInterface.
func (u *userUsecase) GetUserRoleByID(ctx context.Context, assignRoleID uint) (*model.UserRole, error) {
	return u.userRepo.GetUserRoleByID(ctx, assignRoleID)
}

// EditAssignUserToRole implements UserUsecaseInterface.
func (u *userUsecase) EditAssignUserToRole(ctx context.Context, assignRoleID uint, userID uint, roleID uint) error {
	return u.userRepo.EditAssignUserToRole(ctx, assignRoleID, userID, roleID)
}

// AssignUserToRole implements UserUsecaseInterface.
func (u *userUsecase) AssignUserToRole(ctx context.Context, userID uint, roleID uint) error {
	return u.userRepo.AssignUserToRole(ctx, userID, roleID)
}

// NewUserUsecase membuat instance baru dari user usecase
func NewUserUsecase(userRepo repository.UserRepositoryInterface, rabbitMQService service.RabbitMQServiceInterface) UserUsecaseInterface {
	return &userUsecase{userRepo: userRepo, rabbitMQService: rabbitMQService}
}

// CreateUser menangani business logic untuk membuat user baru
func (u *userUsecase) CreateUser(ctx context.Context, user model.User) error {
	// Check context cancellation before proceeding
	select {
	case <-ctx.Done():
		log.Errorf("[Usecase] CreateUser - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		// Proceed with business logic
	}

	password, err := conv.HashPassword(user.Password)
	if err != nil {
		log.Errorf("[Usecase] CreateUser - 2: %v", err)
		return err
	}

	unencryptedPassword := user.Password
	user.Password = password

	// 1. Create user di database (critical operation)
	result, err := u.userRepo.CreateUser(ctx, user)
	if err != nil {
		log.Errorf("[Usecase] CreateUser - Failed to create user in repository: %v", err)
		return err
	}

	// Pastikan user memiliki ID yang valid sebelum mempublish notification
	if result.ID == 0 {
		log.Errorf("[Usecase] CreateUser - User ID is 0 after creation")
		return fmt.Errorf("user ID is invalid after creation")
	}

	// 2. Publish email notification ke RabbitMQ (non-critical operation)
	emailPayload := service.EmailPayload{
		Email:    result.Email,
		Password: unencryptedPassword, // Note: ini sebaiknya temporary password
		Type:     "welcome_email",
		UserID:   result.ID,
		Name:     result.Name,
	}

	// Publish secara async untuk tidak blocking user creation
	go func() {
		if err := u.rabbitMQService.PublishEmail(context.Background(), emailPayload); err != nil {
			// Log error untuk monitoring, tapi jangan return error
			// karena user sudah ter-create di database
			// TODO: Implement retry mechanism atau dead letter queue
			log.Errorf("[Usecase] CreateUser - 3: %v", err)
		}
	}()

	// 3. Publish general notification (opsional)
	notificationPayload := service.NotificationPayload{
		UserID:  result.ID,
		Type:    "user_created",
		Message: "User account created successfully",
		Data: map[string]interface{}{
			"email": result.Email,
			"name":  result.Name,
		},
	}

	go func() {
		if err := u.rabbitMQService.PublishNotification(context.Background(), notificationPayload); err != nil {
			// Log error untuk monitoring
			log.Errorf("[Usecase] CreateUser - 4: %v", err)
		}
	}()

	return nil
}

// GetAllUsers menangani business logic untuk mengambil semua user dengan pagination
func (u *userUsecase) GetAllUsers(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.User, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Usecase] GetAllUsers - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
	}

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get users from repository
	users, totalRecords, err := u.userRepo.GetAllUsers(ctx, page, limit, search, sortBy, sortOrder)
	if err != nil {
		log.Errorf("[Usecase] GetAllUsers - 2: %v", err)
		return nil, 0, err
	}

	return users, totalRecords, nil
}

// GetUserByID menangani business logic untuk mengambil user berdasarkan ID
func (u *userUsecase) GetUserByID(ctx context.Context, id uint) (*model.User, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Usecase] GetUserByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	return u.userRepo.GetUserByID(ctx, id)
}

// GetUserByEmail menangani business logic untuk mengambil user berdasarkan email
func (u *userUsecase) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Usecase] GetUserByEmail - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	return u.userRepo.GetUserByEmail(ctx, email)
}

// UpdateUser menangani business logic untuk mengupdate user
func (u *userUsecase) UpdateUser(ctx context.Context, user model.User) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Usecase] UpdateUser - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	// Update user di database
	if err := u.userRepo.UpdateUser(ctx, user); err != nil {
		log.Errorf("[Usecase] UpdateUser - 2: %v", err)
		return err
	}

	// Publish notification untuk user update
	notificationPayload := service.NotificationPayload{
		UserID:  user.ID,
		Type:    "user_updated",
		Message: "User profile updated successfully",
		Data: map[string]interface{}{
			"email": user.Email,
			"name":  user.Name,
		},
	}

	go func() {
		if err := u.rabbitMQService.PublishNotification(context.Background(), notificationPayload); err != nil {
			// Log error untuk monitoring
			log.Errorf("[Usecase] UpdateUser - 3: %v", err)
		}
	}()

	return nil
}

// DeleteUser menangani business logic untuk menghapus user
func (u *userUsecase) DeleteUser(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Usecase] DeleteUser - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	// Get user info sebelum dihapus untuk notification
	user, err := u.userRepo.GetUserByID(ctx, id)
	if err != nil {
		log.Errorf("[Usecase] DeleteUser - 2: %v", err)
		return err
	}

	// Delete user dari database
	if err := u.userRepo.DeleteUser(ctx, id); err != nil {
		log.Errorf("[Usecase] DeleteUser - 3: %v", err)
		return err
	}

	// Publish notification untuk user deletion
	notificationPayload := service.NotificationPayload{
		UserID:  id,
		Type:    "user_deleted",
		Message: "User account deleted successfully",
		Data: map[string]interface{}{
			"email": user.Email,
			"name":  user.Name,
		},
	}

	go func() {
		if err := u.rabbitMQService.PublishNotification(context.Background(), notificationPayload); err != nil {
			// Log error untuk monitoring
			log.Errorf("[Usecase] DeleteUser - 4: %v", err)
		}
	}()

	return nil
}
