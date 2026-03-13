package service

import (
	handlerModels "github.com/geetayuri/primo11/controllers/models"
	serviceModels "github.com/geetayuri/primo11/core/models"
	dataproviderModels "github.com/geetayuri/primo11/data_provider/models"
)

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(product *handlerModels.CreateProductRequest) (*serviceModels.Product, error) {
	// Convert handler models to data_provider models
	productToCreate := &dataproviderModels.CreateProductRequest{
		Name:        product.Name,
		Description: product.Description,
		SalePrice:   product.SalePrice,
		Price:       product.Price,
	}
	
	// Send Create products to repository
	repositoryResponse, err := s.repository.CreateProduct(productToCreate)
	if err != nil {
		return nil, err
	}

	response := serviceModels.Product{
		ID:          repositoryResponse.ID,
		Name:        repositoryResponse.Name,
		Description: repositoryResponse.Description,
		SalePrice:   repositoryResponse.SalePrice,
		Price:       repositoryResponse.Price,
	}

	return &response, nil
}
