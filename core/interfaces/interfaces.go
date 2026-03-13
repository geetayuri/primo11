package interfaces

import (
	productsHandlerModels "github.com/geetayuri/primo11/controllers/models"
	productsServiceModels "github.com/geetayuri/primo11/core/models"
)

// IProductService defines the interface for product service
type IProductService interface {
	CreateProduct(product *productsHandlerModels.CreateProductRequest) (*productsServiceModels.Product, error)
	UpdateProduct(req *productsHandlerModels.UpdateProductRequest) error
}

// Interface definitions can be extended as needed
// Add other services here following the same pattern
