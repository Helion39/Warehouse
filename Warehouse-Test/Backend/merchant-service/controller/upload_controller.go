package controller

import (
	"warehouse-project-go/merchant-service/controller/response"
	"warehouse-project-go/merchant-service/pkg/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type UploadControllerInterface interface {
	UploadMerchantPhoto(c *fiber.Ctx) error
}

type uploadController struct {
	fileUploadHelper *storage.FileUploadHelper
}

func NewUploadController(fileUploadHelper *storage.FileUploadHelper) UploadControllerInterface {
	return &uploadController{
		fileUploadHelper: fileUploadHelper,
	}
}

// UploadMerchantPhoto implements UploadControllerInterface.
func (u *uploadController) UploadMerchantPhoto(c *fiber.Ctx) error {
	// Get file from form
	file, err := c.FormFile("image")
	if err != nil {
		log.Errorf("[UploadController] UploadMerchantPhoto - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "No file uploaded",
			"error":   err.Error(),
		})
	}

	// Upload to Supabase using FileUploadHelper
	result, err := u.fileUploadHelper.UploadPhoto(c.Context(), file)
	if err != nil {
		log.Errorf("[UploadController] UploadMerchantPhoto - 5: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload file",
			"error":   err.Error(),
		})
	}

	// Create response
	uploadResponse := response.UploadResponse{
		URL:      result.URL,
		Filename: result.Filename,
		Size:     file.Size,
		Type:     file.Header.Get("Content-Type"),
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "File uploaded successfully",
		"data":    uploadResponse,
	})
}
