package app

import "github.com/gofiber/fiber/v2"

// SetupRoutes mengatur semua route untuk aplikasi
// dengan grouping yang terorganisir dan middleware yang sesuai
func SetupRoutes(app *fiber.App, c *Container) {
	api := app.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/login", c.AuthController.Login) // Login

	// Role routes dengan CRUD operations lengkap
	roles := api.Group("/roles")
	roles.Post("/", c.RoleController.CreateRole)      // Create role
	roles.Get("/", c.RoleController.GetAllRoles)      // Get all roles
	roles.Get("/:id", c.RoleController.GetRoleById)   // Get role by ID
	roles.Put("/:id", c.RoleController.UpdateRole)    // Update role
	roles.Delete("/:id", c.RoleController.DeleteRole) // Delete role

	// User routes dengan CRUD operations lengkap
	users := api.Group("/users")
	users.Post("/", c.UserController.CreateUser)                     // Create user
	users.Get("/", c.UserController.GetAllUsers)                     // Get all users
	users.Get("/:id", c.UserController.GetUserByID)                  // Get user by ID
	users.Put("/:id", c.UserController.UpdateUser)                   // Update user
	users.Delete("/:id", c.UserController.DeleteUser)                // Delete user
	users.Get("/role/:roleName", c.UserController.GetUserByRoleName) // Get user by role name

	// User Assign role routes
	assignRole := api.Group("/assign-role")
	assignRole.Get("/", c.UserController.GetAllUserRoles)                 // Get all user roles
	assignRole.Post("/", c.UserController.AssignUserToRole)               // Assign user to role
	assignRole.Get("/:userRoleID", c.UserController.GetUserRoleByID)      // Get user role by ID
	assignRole.Put("/:userRoleID", c.UserController.EditAssignUserToRole) // Edit assign user to role

	// Upload routes
	upload := users.Group("/upload")
	upload.Post("/photo", c.UploadController.UploadPhoto)
	upload.Delete("/photo", c.UploadController.DeletePhoto)
}
