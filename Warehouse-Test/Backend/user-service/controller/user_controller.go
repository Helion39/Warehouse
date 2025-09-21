package controller

import (
	"strconv"
	"warehouse-project-go/user-service/controller/request"
	"warehouse-project-go/user-service/controller/response"
	"warehouse-project-go/user-service/model"
	"warehouse-project-go/user-service/pkg/conv"
	"warehouse-project-go/user-service/pkg/pagination"
	"warehouse-project-go/user-service/pkg/validator"
	"warehouse-project-go/user-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type UserControllerInterface interface {
	CreateUser(c *fiber.Ctx) error
	GetUserByID(c *fiber.Ctx) error
	UpdateUser(c *fiber.Ctx) error
	DeleteUser(c *fiber.Ctx) error
	GetAllUsers(c *fiber.Ctx) error

	GetUserByRoleName(c *fiber.Ctx) error

	AssignUserToRole(c *fiber.Ctx) error
	EditAssignUserToRole(c *fiber.Ctx) error
	GetUserRoleByID(c *fiber.Ctx) error
	GetAllUserRoles(c *fiber.Ctx) error
}

type userController struct {
	userUsecase usecase.UserUsecaseInterface
}

// GetUserByRoleName implements UserControllerInterface.
func (u *userController) GetUserByRoleName(c *fiber.Ctx) error {
	ctx := c.Context()

	roleName := c.Params("roleName")

	users, err := u.userUsecase.GetUserByRoleName(ctx, roleName)
	if err != nil {
		log.Errorf("[UserController] GetUserByRoleName - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get user by role name",
		})
	}

	var userResponses []response.UserResponse
	for _, user := range users {
		roleName := ""
		if len(user.Roles) > 0 {
			roleName = user.Roles[0].Name
		}

		userResponses = append(userResponses, response.UserResponse{
			ID:       user.ID,
			Name:     user.Name,
			Email:    user.Email,
			Phone:    user.Phone,
			Photo:    user.Photo,
			RoleName: roleName,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User by role name retrieved successfully",
		"data":    userResponses,
	})
}

// GetAllUserRoles implements UserControllerInterface.
func (u *userController) GetAllUserRoles(c *fiber.Ctx) error {
	ctx := c.Context()

	// Parse query parameters
	var req request.GetAllUserRolesRequest
	if err := c.QueryParser(&req); err != nil {
		log.Errorf("[UserController] GetAllUserRoles - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[UserController] GetAllUserRoles - 2: %v", err)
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

	// Get user roles from usecase
	userRoles, totalRecords, err := u.userUsecase.GetAllUserRoles(ctx, req.Page, req.Limit, req.Search, req.SortBy, req.SortOrder)
	if err != nil {
		log.Errorf("[UserController] GetAllUserRoles - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get user roles",
		})
	}

	// Convert to response
	var userRoleResponses []response.UserRoleResponse
	for _, userRole := range userRoles {
		userRoleResponses = append(userRoleResponses, response.UserRoleResponse{
			ID:     userRole.ID,
			UserID: userRole.UserID,
			RoleID: userRole.RoleID,
			User: response.UserResponse{
				ID:    userRole.User.ID,
				Name:  userRole.User.Name,
				Phone: userRole.User.Phone,
				Photo: userRole.User.Photo,
			},
			Role: response.RoleResponse{
				ID:   userRole.Role.ID,
				Name: userRole.Role.Name,
			},
		})
	}

	// Calculate pagination info using utility
	paginationInfo := pagination.CalculatePagination(req.Page, req.Limit, totalRecords)

	// Create final response
	response := response.GetAllUserRolesResponse{
		UserRoles: userRoleResponses,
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
		"message": "User roles retrieved successfully",
		"data":    response,
	})
}

// GetUserRoleByID implements UserControllerInterface.
func (u *userController) GetUserRoleByID(c *fiber.Ctx) error {
	ctx := c.Context()

	userRoleIDStr := c.Params("userRoleID")
	userRoleID := conv.StringToUint(userRoleIDStr)

	userRole, err := u.userUsecase.GetUserRoleByID(ctx, userRoleID)
	if err != nil {
		log.Errorf("[UserController] GetUserRoleByID - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get user role by ID",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User role retrieved successfully",
		"data":    userRole,
	})
}

// EditAssignUserToRole implements UserControllerInterface.
func (u *userController) EditAssignUserToRole(c *fiber.Ctx) error {
	ctx := c.Context()

	req := request.AssignUserToRoleRequest{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserController] EditAssignUserToRole - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[UserController] EditAssignUserToRole - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	userRoleIDStr := c.Params("userRoleID")
	userRoleID := conv.StringToUint(userRoleIDStr)

	if err := u.userUsecase.EditAssignUserToRole(ctx, userRoleID, req.UserID, req.RoleID); err != nil {
		log.Errorf("[UserController] EditAssignUserToRole - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to edit assign user to role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User assigned to role successfully",
	})
}

// AssignUserToRole implements UserControllerInterface.
func (u *userController) AssignUserToRole(c *fiber.Ctx) error {
	ctx := c.Context()

	req := request.AssignUserToRoleRequest{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserController] AssignUserToRole - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[UserController] AssignUserToRole - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if err := u.userUsecase.AssignUserToRole(ctx, req.UserID, req.RoleID); err != nil {
		log.Errorf("[UserController] AssignUserToRole - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to assign user to role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User assigned to role successfully",
	})
}

// NewUserController membuat instance baru dari user controller
func NewUserController(userUsecase usecase.UserUsecaseInterface) UserControllerInterface {
	return &userController{
		userUsecase: userUsecase,
	}
}

// CreateUser menangani HTTP request untuk membuat user baru
func (u *userController) CreateUser(c *fiber.Ctx) error {
	// Extract context from Fiber request
	ctx := c.Context()

	req := request.CreateUserRequest{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserController] CreateUser - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[UserController] CreateUser - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	// Create user model
	userModel := model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Phone:    req.Phone,
		Photo:    req.Photo,
	}

	// Pass context to usecase layer
	if err := u.userUsecase.CreateUser(ctx, userModel); err != nil {
		log.Errorf("[UserController] CreateUser - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create user",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User created successfully",
		"data": fiber.Map{
			"email": userModel.Email,
			"name":  userModel.Name,
		},
	})
}

// GetUserByID menangani HTTP request untuk mengambil user berdasarkan ID
func (u *userController) GetUserByID(c *fiber.Ctx) error {
	ctx := c.Context()

	// Get ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Errorf("[UserController] GetUserByID - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid user ID",
		})
	}

	user, err := u.userUsecase.GetUserByID(ctx, uint(id))
	if err != nil {
		log.Errorf("[UserController] GetUserByID - 2: %v", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "User not found",
		})
	}

	// Convert to response
	roleName := ""
	if len(user.Roles) > 0 {
		roleName = user.Roles[0].Name
	}

	userResponse := response.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Phone:    user.Phone,
		Photo:    user.Photo,
		RoleName: roleName,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User retrieved successfully",
		"data":    userResponse,
	})
}

// UpdateUser menangani HTTP request untuk mengupdate user
func (u *userController) UpdateUser(c *fiber.Ctx) error {
	ctx := c.Context()

	// Get ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid user ID",
		})
	}

	req := request.UpdateUserRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	// Create user model
	userModel := model.User{
		ID:    uint(id),
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
		Photo: req.Photo,
	}

	// Hash password if provided
	if req.Password != "" {
		hashedPassword, err := conv.HashPassword(req.Password)
		if err != nil {
			log.Errorf("[UserController] UpdateUser - Hash password error: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to process password",
			})
		}
		userModel.Password = hashedPassword
	}

	if err := u.userUsecase.UpdateUser(ctx, userModel); err != nil {
		log.Errorf("[UserController] UpdateUser: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User updated successfully",
	})
}

// DeleteUser menangani HTTP request untuk menghapus user
func (u *userController) DeleteUser(c *fiber.Ctx) error {
	ctx := c.Context()

	// Get ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid user ID",
		})
	}

	if err := u.userUsecase.DeleteUser(ctx, uint(id)); err != nil {
		log.Errorf("[UserController] DeleteUser: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User deleted successfully",
	})
}

// GetAllUsers menangani HTTP request untuk mengambil semua user
func (u *userController) GetAllUsers(c *fiber.Ctx) error {
	ctx := c.Context()

	// Parse query parameters
	var req request.GetAllUsersRequest
	if err := c.QueryParser(&req); err != nil {
		log.Errorf("[UserController] GetAllUsers - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid query parameters",
		})
	}

	// Validate request
	if err := validator.ValidateStruct(req); err != nil {
		log.Errorf("[UserController] GetAllUsers - 2: %v", err)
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

	// Get users from usecase
	users, totalRecords, err := u.userUsecase.GetAllUsers(ctx, req.Page, req.Limit, req.Search, req.SortBy, req.SortOrder)
	if err != nil {
		log.Errorf("[UserController] GetAllUsers - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get users",
		})
	}

	// Convert to response
	var userResponses []response.UserResponse
	for _, user := range users {
		roleName := ""
		if len(user.Roles) > 0 {
			roleName = user.Roles[0].Name
		}

		userResponse := response.UserResponse{
			ID:       user.ID,
			Name:     user.Name,
			Email:    user.Email,
			Phone:    user.Phone,
			Photo:    user.Photo,
			RoleName: roleName,
		}
		userResponses = append(userResponses, userResponse)
	}

	// Calculate pagination info using utility
	paginationInfo := pagination.CalculatePagination(req.Page, req.Limit, totalRecords)

	// Create final response
	response := response.GetAllUsersResponse{
		Users: userResponses,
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
		"message": "Users retrieved successfully",
		"data":    response,
	})
}
