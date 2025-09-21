package repository

import (
	"context"
	"errors"
	"warehouse-project-go/user-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	CreateUser(ctx context.Context, user model.User) (*model.User, error)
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

type userRepository struct {
	db *gorm.DB
}

// GetUserByRoleID implements UserRepositoryInterface.
func (u *userRepository) GetUserByRoleName(ctx context.Context, roleName string) ([]model.User, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetUserByRoleName - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	users := []model.User{}

	// Gunakan subquery untuk mendapatkan user IDs yang memiliki role tertentu
	subQuery := u.db.Table("user_role").
		Select("user_role.user_id").
		Joins("JOIN roles ON user_role.role_id = roles.id").
		Where("roles.name = ?", roleName)

	// Query utama dengan preload roles
	if err := u.db.WithContext(ctx).
		Where("id IN (?)", subQuery).
		Preload("Roles").
		Find(&users).Error; err != nil {
		log.Errorf("[Repository] GetUserByRoleName - 2: %v", err)
		return nil, err
	}

	return users, nil
}

// GetAllUserRoles implements UserRepositoryInterface.
func (u *userRepository) GetAllUserRoles(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserRole, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetAllUserRoles - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
		// Proceed with database operation
	}

	userRoles := []model.UserRole{}
	var totalRecords int64

	// Build query
	query := u.db.WithContext(ctx).Model(&model.UserRole{})

	// Apply search filter if provided
	if search != "" {
		query = query.Joins("JOIN users ON user_roles.user_id = users.id").
			Joins("JOIN roles ON user_roles.role_id = roles.id").
			Where("users.name ILIKE ? OR users.email ILIKE ? OR roles.name ILIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	// Get total records count
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[Repository] GetAllUserRoles - 2: %v", err)
		return nil, 0, err
	}

	// Apply sorting
	if sortBy != "" {
		if sortOrder == "" {
			sortOrder = "asc"
		}
		query = query.Order(sortBy + " " + sortOrder)
	} else {
		query = query.Order("id desc")
	}

	// Apply pagination
	offset := (page - 1) * limit
	query = query.Offset(offset).Limit(limit)

	// Execute query with preloads
	if err := query.Preload("User").Preload("Role").Find(&userRoles).Error; err != nil {
		log.Errorf("[Repository] GetAllUserRoles - 3: %v", err)
		return nil, 0, err
	}

	return userRoles, totalRecords, nil
}

// GetUserRoleByID implements UserRepositoryInterface.
func (u *userRepository) GetUserRoleByID(ctx context.Context, assignRoleID uint) (*model.UserRole, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetUserRoleByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	userRole := model.UserRole{}

	if err := u.db.WithContext(ctx).Select("id", "user_id", "role_id", "updated_at").
		Preload("User").
		Preload("Role").
		Where("id = ?", assignRoleID).First(&userRole).Error; err != nil {
		log.Errorf("[Repository] GetUserRoleByID - 2: %v", err)
		return nil, err
	}

	return &userRole, nil
}

// EditAssignUserToRole implements UserRepositoryInterface.
func (u *userRepository) EditAssignUserToRole(ctx context.Context, assignRoleID uint, userID uint, roleID uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] EditAssignUserToRole - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	userRole := model.UserRole{}

	if err := u.db.WithContext(ctx).Select("id", "user_id", "role_id").
		Where("id = ?", assignRoleID).First(&userRole).Error; err != nil {
		log.Errorf("[Repository] EditAssignUserToRole - 2: %v", err)
		return err
	}

	userRole.UserID = userID
	userRole.RoleID = roleID

	return u.db.WithContext(ctx).Save(&userRole).Error
}

// AssignUserToRole implements UserRepositoryInterface.
func (u *userRepository) AssignUserToRole(ctx context.Context, userID uint, roleID uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] AssignUserToRole - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	userRole := model.UserRole{
		UserID: userID,
		RoleID: roleID,
	}

	return u.db.WithContext(ctx).Create(&userRole).Error
}

// GetAllUsers implements UserRepositoryInterface.
func (u *userRepository) GetAllUsers(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.User, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetAllUsers - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
		// Proceed with database operation
	}

	// Set default values
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Build query
	query := u.db.WithContext(ctx).Model(&model.User{})

	// Add search filter if provided
	if search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Get total count
	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[Repository] GetAllUsers - Count error: %v", err)
		return nil, 0, err
	}

	// Get paginated data
	modelUsers := []model.User{}
	if err := query.Select("id", "name", "email", "password", "photo", "phone", "created_at").
		Preload("Roles").
		Order(sortBy + " " + sortOrder).
		Offset(offset).
		Limit(limit).
		Find(&modelUsers).Error; err != nil {
		log.Errorf("[Repository] GetAllUsers - 2: %v", err)
		return nil, 0, err
	}

	return modelUsers, totalRecords, nil
}

// CreateUser implements UserRepositoryInterface.
func (u *userRepository) CreateUser(ctx context.Context, user model.User) (*model.User, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] CreateUser - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	err := u.db.WithContext(ctx).Create(&user).Error
	if err != nil {
		log.Errorf("[Repository] CreateUser - Failed to create user: %v", err)
		return nil, err
	}

	// Verify that ID is set
	if user.ID == 0 {
		log.Errorf("[Repository] CreateUser - User ID is still 0 after creation")
		return nil, errors.New("user ID is invalid after creation")
	}

	return &user, nil
}

// DeleteUser implements UserRepositoryInterface.
func (u *userRepository) DeleteUser(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] DeleteUser - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelUser := model.User{}

	if err := u.db.WithContext(ctx).Select("id", "name", "email", "password", "photo", "phone").
		Preload("Roles").Where("id = ?", id).First(&modelUser).Error; err != nil {
		log.Errorf("[Repository] DeleteUser - 2: %v", err)
		return err
	}

	return u.db.WithContext(ctx).Delete(&modelUser).Error
}

// GetUserByEmail implements UserRepositoryInterface.
func (u *userRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetUserByEmail - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}

	modelUser := model.User{}

	if err := u.db.WithContext(ctx).Select("id", "name", "email", "password", "photo", "phone").
		Preload("Roles").Where("email = ?", email).First(&modelUser).Error; err != nil {
		log.Errorf("[Repository] GetUserByEmail - 2: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &modelUser, nil
}

// GetUserByID implements UserRepositoryInterface.
func (u *userRepository) GetUserByID(ctx context.Context, id uint) (*model.User, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] GetUserByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
		// Proceed with database operation
	}
	modelUser := model.User{}

	if err := u.db.WithContext(ctx).Select("id", "name", "email", "password", "photo", "phone").
		Preload("Roles").Where("id = ?", id).First(&modelUser).Error; err != nil {
		log.Errorf("[Repository] GetUserByID - 2: %v", err)
		return nil, err
	}

	return &modelUser, nil
}

// UpdateUser implements UserRepositoryInterface.
func (u *userRepository) UpdateUser(ctx context.Context, user model.User) error {
	select {
	case <-ctx.Done():
		log.Errorf("[Repository] UpdateUser - 1: %v", ctx.Err())
		return ctx.Err()
	default:
		// Proceed with database operation
	}

	modelUser := model.User{}

	if err := u.db.WithContext(ctx).Select("id", "name", "email", "password", "photo", "phone").
		Preload("Roles").Where("id = ?", user.ID).First(&modelUser).Error; err != nil {
		log.Errorf("[Repository] UpdateUser - 2: %v", err)
		return err
	}

	modelUser.Name = user.Name
	modelUser.Email = user.Email
	if user.Password == "" {
		modelUser.Password = user.Password
	}
	modelUser.Photo = user.Photo
	modelUser.Phone = user.Phone

	return u.db.WithContext(ctx).Save(&modelUser).Error
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &userRepository{db: db}
}
