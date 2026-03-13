package repositories

import (
	dataprovidermodels "github.com/geetayuri/primo11/data_provider/models"
)

// IProductRepository defines the interface for product repository
type IProductRepository interface {
	CreateProduct(product *dataprovidermodels.CreateProductRequest) (*dataprovidermodels.Product, error)
	UpdateProduct(req *dataprovidermodels.UpdateProductRequest) (*dataprovidermodels.Product, error)
}

// ICommonRepository defines the interface for common repository operations.
// Extend with database methods as needed; sorting is handled in-memory.
type ICommonRepository interface{}

// Interface definitions can be extended as needed
// Add other repositories here following the same pattern
