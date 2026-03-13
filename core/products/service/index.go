package service

import (
	"github.com/geetayuri/primo11/data_provider/repositories"
)

// ProductService handles business logic for products
type ProductService struct {
	repository repositories.IProductRepository
}

// NewProductService creates a new instance of ProductService
func NewProductService(repository repositories.IProductRepository) *ProductService {
	return &ProductService{
		repository: repository,
	}
}
