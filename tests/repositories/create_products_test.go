package repositories

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	gormlib "gorm.io/gorm"

	"github.com/geetayuri/primo11/data_provider/models"
	repoImpl "github.com/geetayuri/primo11/data_provider/repositories"
	mock_services "github.com/geetayuri/primo11/mocks"
)

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_RequiredFieldsOnly_Success
// Only Name and Price provided (optional Description and SalePrice are nil).
// ─────────────────────────────────────────────────────────────────────────────
func TestCreateProduct_RequiredFieldsOnly_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().Create(gomock.Any()).Return(&gormlib.DB{})
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).Return(&gormlib.DB{})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.CreateProduct(&models.CreateProductRequest{
		Name:  "Test Product",
		Price: 100.00,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_AllFields_Success
// All fields are provided including optional Description and SalePrice.
// ─────────────────────────────────────────────────────────────────────────────
func TestCreateProduct_AllFields_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().Create(gomock.Any()).Return(&gormlib.DB{})
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).Return(&gormlib.DB{})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.CreateProduct(&models.CreateProductRequest{
		Name:        "Full Product",
		Description: strPtr("A great product"),
		SalePrice:   f64Ptr(79.99),
		Price:       99.99,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_CreateError
// Create returns an error → FindOne must NOT be called; error is propagated.
// ─────────────────────────────────────────────────────────────────────────────
func TestCreateProduct_CreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dbErr := errors.New("insert failed")
	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().Create(gomock.Any()).Return(&gormlib.DB{Error: dbErr})
	// FindOne must NOT be called.

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.CreateProduct(&models.CreateProductRequest{
		Name:  "Bad Product",
		Price: 50.00,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestCreateProduct_FindOneError_AfterCreate
// Create succeeds but FindOne returns an error → error is propagated.
// ─────────────────────────────────────────────────────────────────────────────
func TestCreateProduct_FindOneError_AfterCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	findErr := errors.New("record not found")
	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().Create(gomock.Any()).Return(&gormlib.DB{})
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).Return(&gormlib.DB{Error: findErr})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.CreateProduct(&models.CreateProductRequest{
		Name:  "Product",
		Price: 20.00,
	})

	if err == nil {
		t.Fatal("expected error from FindOne, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}
