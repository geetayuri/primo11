package handler

import (
	"github.com/geetayuri/primo11/core/products/service"
)

// ProductsHandler handles all product-related HTTP requests
type ProductsHandler struct {
	Service *service.ProductService
}

// NewProductsHandler creates a new instance of ProductsHandler
func NewProductsHandler(service *service.ProductService) *ProductsHandler {
	return &ProductsHandler{
		Service: service,
	}
}
