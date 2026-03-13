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

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_RequiredFieldsOnly_Success
// ─────────────────────────────────────────────────────────────────────────────
func TestService_CreateProduct_RequiredFieldsOnly_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		CreateProduct(gomock.Any()).
		Return(&dataModels.Product{ID: 1, Name: "Prod", Price: 100}, nil)

	svc := service.NewProductService(mockRepo)
	result, err := svc.CreateProduct(&handlerModels.CreateProductRequest{
		Name:  "Prod",
		Price: 100,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
	if result.ID != 1 {
		t.Errorf("expected ID=1, got %d", result.ID)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_AllFields_Success
// ─────────────────────────────────────────────────────────────────────────────
func TestService_CreateProduct_AllFields_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	desc := "some description"
	salePrice := 79.99
	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		CreateProduct(gomock.Any()).
		Return(&dataModels.Product{
			ID:          2,
			Name:        "Full Prod",
			Description: &desc,
			SalePrice:   &salePrice,
			Price:       99.99,
		}, nil)

	svc := service.NewProductService(mockRepo)
	result, err := svc.CreateProduct(&handlerModels.CreateProductRequest{
		Name:        "Full Prod",
		Description: &desc,
		SalePrice:   &salePrice,
		Price:       99.99,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Name != "Full Prod" {
		t.Errorf("expected Name='Full Prod', got %q", result.Name)
	}
	if result.Description == nil || *result.Description != desc {
		t.Errorf("expected Description=%q", desc)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_RepositoryError
// Repository returns an error → service must propagate it.
// ─────────────────────────────────────────────────────────────────────────────
func TestService_CreateProduct_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dbErr := errors.New("insert failed")
	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		CreateProduct(gomock.Any()).
		Return(nil, dbErr)

	svc := service.NewProductService(mockRepo)
	result, err := svc.CreateProduct(&handlerModels.CreateProductRequest{
		Name:  "Bad Prod",
		Price: 10,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_ResponseMapping
// Verify every field from repository response is correctly mapped.
// ─────────────────────────────────────────────────────────────────────────────
func TestService_CreateProduct_ResponseMapping(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	desc := "mapped desc"
	sale := 49.0
	mockRepo := mock_services.NewMockIProductRepository(ctrl)
	mockRepo.EXPECT().
		CreateProduct(gomock.Any()).
		Return(&dataModels.Product{
			ID:          42,
			Name:        "Mapped",
			Description: &desc,
			SalePrice:   &sale,
			Price:       99,
		}, nil)

	svc := service.NewProductService(mockRepo)
	result, _ := svc.CreateProduct(&handlerModels.CreateProductRequest{Name: "Mapped", Price: 99})

	if result.ID != 42 {
		t.Errorf("ID: want 42, got %d", result.ID)
	}
	if result.Price != 99 {
		t.Errorf("Price: want 99, got %f", result.Price)
	}
	if result.SalePrice == nil || *result.SalePrice != sale {
		t.Errorf("SalePrice: want %f", sale)
	}
}
