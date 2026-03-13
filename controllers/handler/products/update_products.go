package handler

import (
	"strconv"

	"github.com/geetayuri/primo11/controllers/models"
	"github.com/gofiber/fiber/v3"
	gormErrors "gorm.io/gorm"
)

// HandleUpdateProduct partially updates a product by ID.
// Only fields present in the JSON body are written; absent fields are left unchanged.
// Nullable fields (description, sale_price) accept JSON null to clear the column.
//
// @Summary      Partially update a product
// @Description  Update one or more fields of an existing product. Omitted fields are not changed.
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        id   path      int                        true  "Product ID"
// @Param        request body models.UpdateProductRequest  true  "Fields to update"
// @Success      200  {object}  models.APIResponse
// @Failure      400  {object}  models.APIResponse
// @Failure      404  {object}  models.APIResponse
// @Failure      500  {object}  models.APIResponse
// @Router       /products/{id} [patch]
func (h *ProductsHandler) HandleUpdateProduct(c fiber.Ctx) error {
	var request models.UpdateProductRequest
	idStr := c.Params("id")
	// convert id to uint
	rawID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || rawID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_ID",
		})
	}
	request.ID = uint(rawID)

	if err := c.Bind().Body(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_REQUEST_BODY",
		})
	}

	if err := h.Service.UpdateProduct(&request); err != nil {
		if err == gormErrors.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(models.APIResponse{
				Successful: false,
				ErrorCode:  "PRODUCT_NOT_FOUND",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "UPDATE_PRODUCT_FAILED",
		})
	}

	return c.Status(fiber.StatusOK).JSON(models.APIResponse{
		Successful: true,
		ErrorCode:  "",
	})
}
