package constants

// HTTP Status Messages
const (
	StatusSuccess      = "success"
	StatusError        = "error"
	StatusValidation   = "validation_error"
	StatusUnauthorized = "unauthorized"
	StatusForbidden    = "forbidden"
	StatusNotFound     = "not_found"
	StatusServerError  = "server_error"
)

// Error Messages
const (
	ErrInvalidRequest   = "invalid request"
	ErrUnauthorized     = "unauthorized access"
	ErrForbidden        = "forbidden access"
	ErrNotFound         = "resource not found"
	ErrInternalServer   = "internal server error"
	ErrDatabaseError    = "database error"
	ErrValidation       = "validation error"
)

// Success Messages
const (
	MsgSuccess           = "request successful"
	MsgProductCreated    = "product created successfully"
	MsgProductUpdated    = "product updated successfully"
	MsgProductDeleted    = "product deleted successfully"
	MsgProductRetrieved  = "products retrieved successfully"
)
