package app

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, c *Container) {
	api := app.Group("/api/v1")
	categories := api.Group("/categories")
	products := api.Group("/products")
	upload := api.Group("/upload")

	categories.Get("/", c.CategoryController.GetAllCategories)
	categories.Post("/", c.CategoryController.CreateCategory)
	categories.Get("/:id", c.CategoryController.GetCategoryByID)
	categories.Put("/:id", c.CategoryController.UpdateCategory)
	categories.Delete("/:id", c.CategoryController.DeleteCategory)

	products.Get("/", c.ProductController.GetAllProducts)
	products.Post("/", c.ProductController.CreateProduct)
	products.Get("/:id", c.ProductController.GetProductByID)
	products.Get("/barcode/:barcode", c.ProductController.GetProductByBarcode)
	products.Put("/:id", c.ProductController.UpdateProduct)
	products.Delete("/:id", c.ProductController.DeleteProduct)

	// Upload routes
	upload.Post("/product-image", c.UploadController.UploadProductImage)
	upload.Post("/category-image", c.UploadController.UploadCategoryImage)
	upload.Delete("/product-image", c.UploadController.DeleteProductImage)
	upload.Delete("/category-image", c.UploadController.DeleteCategoryImage)
}
