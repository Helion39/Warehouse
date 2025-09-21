package controller

import (
	"warehouse-project-go/product-service/controller/response"
	"warehouse-project-go/product-service/pkg/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type UploadControllerInterface interface {
	UploadProductImage(ctx *fiber.Ctx) error
	UploadCategoryImage(ctx *fiber.Ctx) error
	DeleteProductImage(ctx *fiber.Ctx) error
	DeleteCategoryImage(ctx *fiber.Ctx) error
}

type uploadController struct {
	fileUploadHelper *storage.FileUploadHelper
}

// UploadProductImage handles product image upload
func (u *uploadController) UploadProductImage(ctx *fiber.Ctx) error {
	// Get uploaded file
	file, err := ctx.FormFile("image")
	if err != nil {
		log.Errorf("[UploadController] UploadProductImage - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "No image file provided",
			"error":   err.Error(),
		})
	}

	// Upload image
	result, err := u.fileUploadHelper.UploadProductImage(ctx.Context(), file)
	if err != nil {
		log.Errorf("[UploadController] UploadProductImage - 2: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload product image",
			"error":   err.Error(),
		})
	}

	uploadResponse := response.UploadResponse{
		URL:      result.URL,
		Path:     result.Path,
		Filename: result.Filename,
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product image uploaded successfully",
		"data":    uploadResponse,
	})
}

// UploadCategoryImage handles category image upload
func (u *uploadController) UploadCategoryImage(ctx *fiber.Ctx) error {
	// Get uploaded file
	file, err := ctx.FormFile("image")
	if err != nil {
		log.Errorf("[UploadController] UploadCategoryImage - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "No image file provided",
			"error":   err.Error(),
		})
	}

	// Upload image
	result, err := u.fileUploadHelper.UploadCategoryImage(ctx.Context(), file)
	if err != nil {
		log.Errorf("[UploadController] UploadCategoryImage - 2: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload category image",
			"error":   err.Error(),
		})
	}

	uploadResponse := response.UploadResponse{
		URL:      result.URL,
		Path:     result.Path,
		Filename: result.Filename,
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Category image uploaded successfully",
		"data":    uploadResponse,
	})
}

// DeleteProductImage handles product image deletion
func (u *uploadController) DeleteProductImage(ctx *fiber.Ctx) error {
	filePath := ctx.Query("path")
	if filePath == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "File path is required",
		})
	}

	err := u.fileUploadHelper.DeleteProductImage(ctx.Context(), filePath)
	if err != nil {
		log.Errorf("[UploadController] DeleteProductImage - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete product image",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Product image deleted successfully",
	})
}

// DeleteCategoryImage handles category image deletion
func (u *uploadController) DeleteCategoryImage(ctx *fiber.Ctx) error {
	filePath := ctx.Query("path")
	if filePath == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "File path is required",
		})
	}

	err := u.fileUploadHelper.DeleteCategoryImage(ctx.Context(), filePath)
	if err != nil {
		log.Errorf("[UploadController] DeleteCategoryImage - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete category image",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Category image deleted successfully",
	})
}

func NewUploadController(fileUploadHelper *storage.FileUploadHelper) UploadControllerInterface {
	return &uploadController{
		fileUploadHelper: fileUploadHelper,
	}
}
