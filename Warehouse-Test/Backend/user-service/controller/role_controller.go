package controller

import (
	"warehouse-project-go/user-service/controller/request"
	"warehouse-project-go/user-service/controller/response"
	"warehouse-project-go/user-service/model"
	"warehouse-project-go/user-service/pkg/conv"
	"warehouse-project-go/user-service/pkg/validator"
	"warehouse-project-go/user-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type RoleControllerInterface interface {
	CreateRole(c *fiber.Ctx) error
	GetRoleById(c *fiber.Ctx) error
	GetAllRoles(c *fiber.Ctx) error
	UpdateRole(c *fiber.Ctx) error
	DeleteRole(c *fiber.Ctx) error
}

type roleController struct {
	roleUsecase usecase.RoleUsecaseInterface
}

// CreateRole implements RoleControllerInterface.
// Method ini menangani HTTP request untuk membuat role baru
// dengan context dari Fiber untuk timeout dan observability
func (r *roleController) CreateRole(c *fiber.Ctx) error {
	// Extract context from Fiber request
	ctx := c.Context()

	req := request.CreateRoleRequest{}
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

	reqModel := model.Role{
		Name: req.Name,
	}

	// Pass context to usecase layer
	if err := r.roleUsecase.CreateRole(ctx, reqModel); err != nil {
		log.Errorf("[RoleController - 1] CreateRole: %v", err)
		if err.Error() == "400" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Role already exists",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create role",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Role created successfully",
	})
}

// DeleteRole implements RoleControllerInterface.
// Method ini menangani HTTP request untuk menghapus role
// dengan context dari Fiber untuk timeout dan observability
func (r *roleController) DeleteRole(c *fiber.Ctx) error {
	// Extract context from Fiber request
	ctx := c.Context()

	id := c.Params("id")

	// Pass context to usecase layer
	if err := r.roleUsecase.DeleteRole(ctx, id); err != nil {
		log.Errorf("[RoleController - 1] DeleteRole: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Role deleted successfully",
	})
}

// GetAllRoles implements RoleControllerInterface.
// Method ini menangani HTTP request untuk mengambil semua role
// dengan context dari Fiber untuk timeout dan observability
func (r *roleController) GetAllRoles(c *fiber.Ctx) error {
	// Extract context from Fiber request
	ctx := c.Context()

	resRole := []response.RoleResponse{}

	// Pass context to usecase layer
	roles, err := r.roleUsecase.GetAllRoles(ctx)
	if err != nil {
		log.Errorf("[RoleController - 1] GetAllRoles: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get all roles",
		})
	}

	for _, role := range roles {
		resRole = append(resRole, response.RoleResponse{
			ID:         role.ID,
			Name:       role.Name,
			CountUsers: len(role.Users),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Roles fetched successfully",
		"data":    resRole,
	})
}

// GetRoleById implements RoleControllerInterface.
// Method ini menangani HTTP request untuk mengambil role berdasarkan ID
// dengan context dari Fiber untuk timeout dan observability
func (r *roleController) GetRoleById(c *fiber.Ctx) error {
	// Extract context from Fiber request
	ctx := c.Context()

	resRole := response.RoleResponse{}

	id := c.Params("id")

	// Pass context to usecase layer
	role, err := r.roleUsecase.GetRoleById(ctx, id)
	if err != nil {
		log.Errorf("[RoleController - 1] GetRoleById: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get role by id",
		})
	}

	resRole.ID = role.ID
	resRole.Name = role.Name
	resRole.CountUsers = len(role.Users)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Role fetched successfully",
		"data":    resRole,
	})
}

// UpdateRole implements RoleControllerInterface.
// Method ini menangani HTTP request untuk mengupdate role
// dengan context dari Fiber untuk timeout dan observability
func (r *roleController) UpdateRole(c *fiber.Ctx) error {
	// Extract context from Fiber request
	ctx := c.Context()

	req := request.CreateRoleRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	id := c.Params("id")

	if err := validator.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	idUint := conv.StringToUint(id)
	reqModel := model.Role{
		ID:   idUint,
		Name: req.Name,
	}

	// Pass context to usecase layer
	if err := r.roleUsecase.UpdateRole(ctx, reqModel); err != nil {
		log.Errorf("[RoleController - 1] UpdateRole: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update role",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Role updated successfully",
	})
}

func NewRoleController(roleUsecase usecase.RoleUsecaseInterface) RoleControllerInterface {
	return &roleController{roleUsecase: roleUsecase}
}
