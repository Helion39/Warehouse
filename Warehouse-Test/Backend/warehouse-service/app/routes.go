package app

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, c *Container) {
	api := app.Group("/api/v1")

	warehouse := api.Group("/warehouses")
	warehouse.Get("/", c.WarehouseController.GetAllWarehouses)
	warehouse.Get("/:id", c.WarehouseController.GetWarehouseByID)
	warehouse.Post("/", c.WarehouseController.CreateWarehouse)
	warehouse.Put("/:id", c.WarehouseController.UpdateWarehouse)
	warehouse.Delete("/:id", c.WarehouseController.DeleteWarehouse)

	warehouse.Get("/:id/detail", c.WarehouseController.DetailWarehouse)
	warehouse.Get("/:id/detail/:product_id", c.WarehouseController.DetailWarehouseProductByID)
	warehouse.Post("/:id/detail", c.WarehouseController.CreateWarehouseProduct)
	warehouse.Put("/:id/detail/:product_id", c.WarehouseController.UpdateWarehouseProduct)
	warehouse.Delete("/:id/detail/:product_id", c.WarehouseController.DeleteWarehouseProduct)
	warehouse.Get("/:id/detail/:product_id/total-stock", c.WarehouseController.GetWarehouseProductByWarehouseAndProduct)

	// Endpoint untuk mendapatkan total stock product di semua warehouse
	warehouse.Get("/products/:product_id/total-stock", c.WarehouseController.GetProductTotalStock)

	// Endpoint untuk menghapus semua warehouse products berdasarkan product ID
	warehouse.Delete("/products/product/:product_id", c.WarehouseController.DeleteAllProductWarehouseProducts)

	// Endpoint untuk mendapatkan warehouse product berdasarkan product ID
	warehouse.Get("/products/:product_id/warehouse", c.WarehouseController.GetWarehouseProductByProductID)

	upload := api.Group("/upload-warehouse")
	upload.Post("/", c.UploadController.UploadPhoto)
	upload.Delete("/", c.UploadController.DeletePhoto)
}
