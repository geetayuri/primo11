package repositories

import (
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/golang/mock/gomock"
	gormlib "gorm.io/gorm"

	"github.com/geetayuri/primo11/data_provider/models"
	repoImpl "github.com/geetayuri/primo11/data_provider/repositories"
	mock_services "github.com/geetayuri/primo11/mocks"
)

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_NameOnly_Success
// Only Name is provided; UpdateProduct must issue one UPDATE then call FindOne.
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_NameOnly_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sqlMock, gormDB, closeDB := NewTestDB(t)
	defer closeDB()

	sqlMock.ExpectExec(`UPDATE "products2"`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().GetDB().Return(gormDB)
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).
		Return(&gormlib.DB{})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{
		ID:   1,
		Name: strPtr("Updated Name"),
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
	if e := sqlMock.ExpectationsWereMet(); e != nil {
		t.Errorf("unmet sql expectations: %v", e)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_AllFields_Success
// All four fields are provided (including non-nil nullable values).
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_AllFields_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sqlMock, gormDB, closeDB := NewTestDB(t)
	defer closeDB()

	sqlMock.ExpectExec(`UPDATE "products2"`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().GetDB().Return(gormDB)
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).
		Return(&gormlib.DB{})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{
		ID:          2,
		Name:        strPtr("Full Update"),
		Description: strPtrPtr("Some description"),
		SalePrice:   f64PtrPtr(49.99),
		Price:       f64Ptr(99.99),
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
	if e := sqlMock.ExpectationsWereMet(); e != nil {
		t.Errorf("unmet sql expectations: %v", e)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_NullableFieldsSetToNull_Success
// Description and SalePrice are sent with an inner nil pointer (→ SQL NULL).
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_NullableFieldsSetToNull_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sqlMock, gormDB, closeDB := NewTestDB(t)
	defer closeDB()

	sqlMock.ExpectExec(`UPDATE "products2"`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().GetDB().Return(gormDB)
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).
		Return(&gormlib.DB{})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{
		ID:          3,
		Description: nilStrPtrPtr(), // outer non-nil → include; inner nil → NULL
		SalePrice:   nilF64PtrPtr(), // outer non-nil → include; inner nil → NULL
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
	if e := sqlMock.ExpectationsWereMet(); e != nil {
		t.Errorf("unmet sql expectations: %v", e)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_NoFieldsProvided_Success
// No fields → updates map stays empty → GetDB must NOT be called; only FindOne.
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_NoFieldsProvided_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	// GetDB must NOT be called – gomock will fail the test if it is.
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).
		Return(&gormlib.DB{})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{ID: 4})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil product")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_UpdateError
// DB returns an error during UPDATE → UpdateProduct must return the error
// immediately, without calling FindOne.
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_UpdateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sqlMock, gormDB, closeDB := NewTestDB(t)
	defer closeDB()

	dbErr := errors.New("connection lost")
	sqlMock.ExpectExec(`UPDATE "products2"`).WillReturnError(dbErr)

	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().GetDB().Return(gormDB)
	// FindOne must NOT be called after update failure.

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{
		ID:   5,
		Name: strPtr("Fail"),
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result on error, got %+v", result)
	}
	if e := sqlMock.ExpectationsWereMet(); e != nil {
		t.Errorf("unmet sql expectations: %v", e)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_FindOneError_AfterUpdate
// UPDATE succeeds but FindOne returns an error.
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_FindOneError_AfterUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sqlMock, gormDB, closeDB := NewTestDB(t)
	defer closeDB()

	sqlMock.ExpectExec(`UPDATE "products2"`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	findErr := errors.New("record not found")
	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().GetDB().Return(gormDB)
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).
		Return(&gormlib.DB{Error: findErr})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{
		ID:   6,
		Name: strPtr("SomeName"),
	})

	if err == nil {
		t.Fatal("expected error from FindOne, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
	if e := sqlMock.ExpectationsWereMet(); e != nil {
		t.Errorf("unmet sql expectations: %v", e)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestUpdateProduct_FindOneError_NoUpdates
// No fields provided → UPDATE skipped; FindOne returns an error.
// ─────────────────────────────────────────────────────────────────────────────
func TestUpdateProduct_FindOneError_NoUpdates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	findErr := errors.New("not found")
	mockIDB := mock_services.NewMockIDatabase(ctrl)
	mockIDB.EXPECT().FindOne(gomock.Any(), gomock.Any()).
		Return(&gormlib.DB{Error: findErr})

	repo := repoImpl.NewProductRepository(mockIDB)
	result, err := repo.UpdateProduct(&models.UpdateProductRequest{ID: 7})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}
