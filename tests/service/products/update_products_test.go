package products

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"

	handlerModels "github.com/geetayuri/primo11/controllers/models"
	"github.com/geetayuri/primo11/core/products/service"
	dataModels "github.com/geetayuri/primo11/data_provider/models"
	mock_services "github.com/geetayuri/primo11/mocks"
)

func strPtr(s string) *string       { return &s }
func strPtrPtr(s string) **string   { p := strPtr(s); return &p }
func nilStrPtrPtr() **string        { var p *string; return &p }
func f64Ptr(f float64) *float64     { return &f }
func f64PtrPtr(f float64) **float64 { p := f64Ptr(f); return &p }
func nilF64PtrPtr() **float64       { var p *float64; return &p }

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_NameOnly_Success
// ─────────────────────────────────────────────────────────────────────────────
func TestService_UpdateProduct_NameOnly_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		UpdateProduct(gomock.Any()).
		Return(&dataModels.Product{ID: 1, Name: "New Name", Price: 50}, nil)

	svc := service.NewProductService(mockRepo)
	err := svc.UpdateProduct(&handlerModels.UpdateProductRequest{
		ID:   1,
		Name: strPtr("New Name"),
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_AllFields_Success
// ─────────────────────────────────────────────────────────────────────────────
func TestService_UpdateProduct_AllFields_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		UpdateProduct(gomock.Any()).
		Return(&dataModels.Product{ID: 2, Name: "Full", Price: 99}, nil)

	svc := service.NewProductService(mockRepo)
	err := svc.UpdateProduct(&handlerModels.UpdateProductRequest{
		ID:          2,
		Name:        strPtr("Full"),
		Description: strPtrPtr("desc"),
		SalePrice:   f64PtrPtr(49.99),
		Price:       f64Ptr(99),
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_NullableFieldsSetToNull_Success
// Description and SalePrice provided as outer-non-nil / inner-nil → NULL.
// ─────────────────────────────────────────────────────────────────────────────
func TestService_UpdateProduct_NullableFieldsSetToNull_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		UpdateProduct(gomock.Any()).
		Return(&dataModels.Product{ID: 3}, nil)

	svc := service.NewProductService(mockRepo)
	err := svc.UpdateProduct(&handlerModels.UpdateProductRequest{
		ID:          3,
		Description: nilStrPtrPtr(),
		SalePrice:   nilF64PtrPtr(),
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_NoFieldsProvided_Success
// Empty request → repository still called; no error.
// ─────────────────────────────────────────────────────────────────────────────
func TestService_UpdateProduct_NoFieldsProvided_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		UpdateProduct(gomock.Any()).
		Return(&dataModels.Product{ID: 4}, nil)

	svc := service.NewProductService(mockRepo)
	err := svc.UpdateProduct(&handlerModels.UpdateProductRequest{ID: 4})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_RepositoryError
// Repository returns an error → service propagates it.
// ─────────────────────────────────────────────────────────────────────────────
func TestService_UpdateProduct_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dbErr := errors.New("db connection lost")
	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		UpdateProduct(gomock.Any()).
		Return(nil, dbErr)

	svc := service.NewProductService(mockRepo)
	err := svc.UpdateProduct(&handlerModels.UpdateProductRequest{
		ID:   5,
		Name: strPtr("Fail"),
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != dbErr.Error() {
		t.Errorf("expected %q, got %q", dbErr, err)
	}
}
