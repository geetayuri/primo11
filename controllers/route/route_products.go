package route

import (
	"github.com/geetayuri/primo11/controllers/handler/products"
	"github.com/geetayuri/primo11/core/products/service"
	"github.com/gofiber/fiber/v3"
)

// ProductsRoute handles all product-related routes
type ProductsRoute struct {
	handler *handler.ProductsHandler
}

// NewProductsRoute creates a new instance of ProductsRoute
func NewProductsRoute(service *service.ProductService) *ProductsRoute {
	return &ProductsRoute{
		handler: handler.NewProductsHandler(service),
	}
}

// RegisterProductsRoutes registers all product routes to the Fiber app
func (r *ProductsRoute) RegisterProductsRoutes(app *fiber.App) {
	// POST routes
	app.Post("/products", r.handler.HandleCreateProduct)
	app.Patch("/products/:id", r.handler.HandleUpdateProduct)
}
