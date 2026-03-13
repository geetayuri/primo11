package handler

import (
	"github.com/geetayuri/primo11/controllers/models"
	"github.com/geetayuri/primo11/utils/validation"
	"github.com/gofiber/fiber/v3"
)

// SortingCommon merges three integer arrays and returns the result sorted ascending.
//
// @Summary      Merge and sort three integer arrays
// @Description  Accepts three integer arrays and returns a single array sorted ascending.
//
//	collection_1 must be sorted descending (max → min);
//	collection_2 and collection_3 must be sorted ascending (min → max).
//
// @Tags         Common
// @Accept       json
// @Produce      json
// @Param        request body models.SortingRequest true "Sorting request"
// @Success      200 {object} models.APIResponse
// @Failure      400 {object} models.APIResponse
// @Router       /sorting [post]
func (h *CommonHandler) SortingCommon(c fiber.Ctx) error {
	var req models.SortingRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_REQUEST_BODY",
			Data:       nil,
		})
	}

	if err := validation.ValidateStructCtx(c, &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Successful: false,
			ErrorCode:  "INVALID_REQUEST_BODY",
			Data:       err.Error(),
		})
	}

	result := h.Service.Merge(req.Collection1, req.Collection2, req.Collection3)

	return c.Status(fiber.StatusOK).JSON(models.APIResponse{
		Successful: true,
		ErrorCode:  "",
		Data:       result,
	})
}
