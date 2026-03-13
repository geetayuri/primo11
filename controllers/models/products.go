package models

// CreateProductRequest is the request body for POST /product
type CreateProductRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price" validate:"omitempty,gt=0"`
	Price       float64  `json:"price" validate:"required,gt=0"`
}

// UpdateProductRequest is the request body for PATCH /products/:id.
// Pointer fields are nil when the client did not send the field (undefined).
// For nullable fields (Description, SalePrice), the outer pointer tracks presence
// and the inner pointer tracks whether the value is null.
type UpdateProductRequest struct {
	ID          uint
	Name        *string   // nil = not provided; non-nil = update to value
	Description **string  // nil = not provided; &nil = set to null; &value = update to value
	SalePrice   **float64 // nil = not provided; &nil = set to null; &value = update to value
	Price       *float64  // nil = not provided; non-nil = update to value
}
