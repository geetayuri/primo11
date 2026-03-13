package models

import (
	"time"
)

type CreateProductRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price" validate:"omitempty,gt=0"`
	Price       float64  `json:"price" validate:"required,gt=0"`
}

// UpdateProductRequest carries only the fields the caller wants to change.
// Nil outer pointer = field not provided (skip update).
// Non-nil outer pointer on double-pointer fields = field was sent; inner nil = set to NULL.
type UpdateProductRequest struct {
	ID          uint
	Name        *string   // nil = not provided
	Description **string  // nil = not provided; &nil = set to null; &value = set to value
	SalePrice   **float64 // nil = not provided; &nil = set to null; &value = set to value
	Price       *float64  // nil = not provided
}

// Product represents the product data model in the database
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Description *string   `gorm:"type:text" json:"description"`
	SalePrice   *float64  `gorm:"type:decimal(10,2)" json:"sale_price"`
	Price       float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName specifies the table name for the Product model
func (Product) TableName() string {
	return "products2"
}
