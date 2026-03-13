package service

import (
	handlerModels "github.com/geetayuri/primo11/controllers/models"
	dataproviderModels "github.com/geetayuri/primo11/data_provider/models"
)

// UpdateProduct applies a partial update to the product identified by req.ID.
// Only fields explicitly provided by the caller (non-nil outer pointer) are updated.
func (s *ProductService) UpdateProduct(req *handlerModels.UpdateProductRequest) error {
	repoReq := &dataproviderModels.UpdateProductRequest{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		SalePrice:   req.SalePrice,
		Price:       req.Price,
	}

	_, err := s.repository.UpdateProduct(repoReq)
	return err
}
