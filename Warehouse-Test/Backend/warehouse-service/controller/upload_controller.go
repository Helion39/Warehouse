package controller

import (
	"warehouse-project-go/warehouse-service/controller/response"
	"warehouse-project-go/warehouse-service/pkg/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type UploadControllerInterface interface {
	UploadPhoto(ctx *fiber.Ctx) error
	DeletePhoto(ctx *fiber.Ctx) error
}

type uploadController struct {
	fileUploadHelper *storage.FileUploadHelper
}

// UploadProductImage handles product image upload
func (u *uploadController) UploadPhoto(ctx *fiber.Ctx) error {
	// Get uploaded file
	file, err := ctx.FormFile("image")
	if err != nil {
		log.Errorf("[UploadController] UploadPhoto - 1: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "No image file provided",
			"error":   err.Error(),
		})
	}

	// Upload image
	result, err := u.fileUploadHelper.UploadPhoto(ctx.Context(), file)
	if err != nil {
		log.Errorf("[UploadController] UploadPhoto - 2: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload photo",
			"error":   err.Error(),
		})
	}

	uploadResponse := response.UploadResponse{
		URL:      result.URL,
		Path:     result.Path,
		Filename: result.Filename,
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Photo uploaded successfully",
		"data":    uploadResponse,
	})
}

// DeleteCategoryImage handles category image deletion
func (u *uploadController) DeletePhoto(ctx *fiber.Ctx) error {
	filePath := ctx.Query("path")
	if filePath == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "File path is required",
		})
	}

	err := u.fileUploadHelper.DeletePhoto(ctx.Context(), filePath)
	if err != nil {
		log.Errorf("[UploadController] DeletePhoto - 1: %v", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete photo",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Photo deleted successfully",
	})
}

func NewUploadController(fileUploadHelper *storage.FileUploadHelper) UploadControllerInterface {
	return &uploadController{
		fileUploadHelper: fileUploadHelper,
	}
}
