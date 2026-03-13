package repositories

import (
	"github.com/geetayuri/primo11/data_provider/models"
	"github.com/geetayuri/primo11/pkg/databases/gorm"
)

// Repository handles all product data operations
type Repository struct {
	db gorm.IDatabase
}

// NewProductRepository creates a new instance of ProductRepository
func NewProductRepository(database gorm.IDatabase) *Repository {
	return &Repository{
		db: database,
	}
}

// CreateProduct creates a new product and returns the full record selected from DB
func (r *Repository) CreateProduct(req *models.CreateProductRequest) (*models.Product, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		SalePrice:   req.SalePrice,
		Price:       req.Price,
	}
	if err := r.db.Create(product).Error; err != nil {
		return nil, err
	}

	created := &models.Product{}
	if err := r.db.FindOne(created, product.ID).Error; err != nil {
		return nil, err
	}
	return created, nil
}

// UpdateProduct applies a partial update to an existing product and returns the updated record.
// Only fields with a non-nil outer pointer are written; for double-pointer fields a nil inner
// pointer explicitly sets the column to NULL.
func (r *Repository) UpdateProduct(req *models.UpdateProductRequest) (*models.Product, error) {
	updates := map[string]interface{}{}

	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description // may be nil → NULL
	}
	if req.SalePrice != nil {
		updates["sale_price"] = *req.SalePrice // may be nil → NULL
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}

	if len(updates) > 0 {
		if err := r.db.GetDB().Model(&models.Product{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	product := &models.Product{}
	if err := r.db.FindOne(product, req.ID).Error; err != nil {
		return nil, err
	}
	return product, nil
}
