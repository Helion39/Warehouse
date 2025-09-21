package controller

import (
	"warehouse-project-go/user-service/controller/request"
	"warehouse-project-go/user-service/controller/response"
	"warehouse-project-go/user-service/pkg/conv"
	"warehouse-project-go/user-service/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type AuthControllerInterface interface {
	Login(c *fiber.Ctx) error
}
type AuthController struct {
	userService usecase.UserUsecaseInterface
}

// Login implements AuthControllerInterface.
func (a *AuthController) Login(c *fiber.Ctx) error {
	loginRequest := request.LoginRequest{}
	if err := c.BodyParser(&loginRequest); err != nil {
		log.Errorf("[Controller] Login - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	user, err := a.userService.GetUserByEmail(c.Context(), loginRequest.Email)
	if err != nil {
		log.Errorf("[Controller] Login - 2: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Internal server error",
		})
	}

	if user == nil {
		log.Errorf("[Controller] Login - 3: User not found")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid email or password",
		})
	}

	isSame := conv.CheckPasswordHash(loginRequest.Password, user.Password)
	if !isSame {
		log.Errorf("[Controller] Login - 4: Invalid password")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid email or password",
		})
	}

	// Extract roles from user
	var roles []string
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	// Create response for API Gateway
	loginResponse := response.LoginResponse{
		UserID: user.ID,
		Email:  user.Email,
		Roles:  roles,
	}

	c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Login successful",
		"data":    loginResponse,
	})
	return nil
}

func NewAuthController(userService usecase.UserUsecaseInterface) AuthControllerInterface {
	return &AuthController{userService: userService}
}
