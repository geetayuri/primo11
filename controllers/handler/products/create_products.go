package handler

import (
	"github.com/geetayuri/primo11/controllers/models"
	_ "github.com/geetayuri/primo11/core/models" // for swagger
	"github.com/geetayuri/primo11/utils/validation"
	"github.com/gofiber/fiber/v3"
)

// HandleCreateProduct creates a new product
// @Summary Create a new product
// @Description Create a new product with name, description (nullable), sale_price (nullable), and price
// @Tags Products
// @Accept json
// @Produce json
// @Param request body models.CreateProductRequest true "Product creation request"
// @Success 201 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Router /products [post]
func (h *ProductsHandler) HandleCreateProduct(c fiber.Ctx) error {
	var request models.CreateProductRequest
	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_REQUEST_BODY",
			Data:       nil,
		})
	}

	if err := validation.ValidateStructCtx(c, &request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_REQUEST_BODY",
			Data:       err.Error(),
		})
	}

	response, err := h.Service.CreateProduct(&request)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "CREATE_PRODUCT_FAILED",
			Data:       nil,
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.APIResponse{
		Successful: true,
		ErrorCode:  "",
		Data: response,
	})
}
