package app

import (
	"warehouse-project-go/transaction-service/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, c *Container) {
	// Midtrans callback endpoint - tidak perlu authentication karena dipanggil oleh Midtrans
	// Route ini harus berada di luar group yang memerlukan authentication
	app.Post("/api/v1/midtrans/callback", c.TransactionController.MidtransCallback)

	api := app.Group("/api/v1", middleware.GatewayAuth())

	// Dashboard routes dengan role-based authorization
	dashboard := api.Group("/dashboard")

	// Manager dashboard - hanya bisa diakses oleh Manager
	dashboard.Get("/manager", middleware.ManagerAuthMiddleware(), c.DashboardController.GetManagerDashboard)

	// Keeper dashboard - hanya bisa diakses oleh Keeper
	dashboard.Get("/keeper", middleware.KeeperAuthMiddleware(), c.DashboardController.GetKeeperDashboard)

	// Dashboard by merchant - hanya bisa diakses oleh Keeper
	dashboard.Get("/keeper/merchant/:merchant_id", middleware.KeeperAuthMiddleware(), c.DashboardController.GetDashboardByMerchant)

	// Transactions routes
	transactions := api.Group("/transactions")

	// Dashboard routes (read-only) - hanya bisa diakses oleh Manager/Keeper
	transactions.Get("/", middleware.ManagerOrKeeperAuthMiddleware(), c.DashboardController.GetTransactions)
	transactions.Get("/by-merchants", middleware.ManagerOrKeeperAuthMiddleware(), c.DashboardController.GetTransactionByMerchants)

	// Payment routes - bisa diakses oleh semua user yang terautentikasi
	transactions.Post("/", c.TransactionController.CreateTransaction) // Create transaction dengan QRIS

	// Get transactions with product data - bisa diakses oleh semua user yang terautentikasi
	transactions.Get("/with-products", c.TransactionController.GetTransactions) // Get transactions dengan data product lengkap
}
