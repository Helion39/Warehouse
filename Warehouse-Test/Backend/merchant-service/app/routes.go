package app

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, c *Container) {
	api := app.Group("/api/v1")

	merchant := api.Group("/merchants")
	merchant.Get("/", c.MerchantController.GetMerchants)
	merchant.Get("/stats", c.MerchantController.GetMerchantStats)
	merchant.Get("/:id", c.MerchantController.GetMerchantByID)
	merchant.Post("/", c.MerchantController.CreateMerchant)
	merchant.Put("/:id", c.MerchantController.UpdateMerchant)
	merchant.Delete("/:id", c.MerchantController.DeleteMerchant)

	merchantProduct := api.Group("/merchant-products")
	merchantProduct.Get("/", c.MerchantProductController.GetMerchantProducts)
	merchantProduct.Get("/:id", c.MerchantProductController.GetMerchantProductByID)
	merchantProduct.Get("/barcode/:barcode", c.MerchantProductController.GetMerchantProductByBarcode)
	merchantProduct.Post("/", c.MerchantProductController.CreateMerchantProduct)
	merchantProduct.Put("/:id", c.MerchantProductController.UpdateMerchantProduct)
	merchantProduct.Delete("/:id", c.MerchantProductController.DeleteMerchantProduct)

	// Endpoint untuk mendapatkan total stock product di semua merchant
	merchantProduct.Get("/:product_id/total-stock", c.MerchantProductController.GetProductTotalStock)

	// Endpoint untuk menghapus semua merchant products berdasarkan product ID
	merchantProduct.Delete("/product/:product_id", c.MerchantProductController.DeleteAllProductMerchantProducts)

	upload := api.Group("/upload-merchant")
	upload.Post("/", c.UploadController.UploadMerchantPhoto)
}
