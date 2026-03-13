package repositories

import (
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	gormlib "gorm.io/gorm"
)

// NewTestDB creates a sqlmock-backed *gorm.DB with SkipDefaultTransaction so that
// individual UPDATE statements do not require BEGIN/COMMIT expectations.
func NewTestDB(t *testing.T) (sqlmock.Sqlmock, *gormlib.DB, func()) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	gormDB, err := gormlib.Open(
		postgres.New(postgres.Config{Conn: sqlDB}),
		&gormlib.Config{SkipDefaultTransaction: true},
	)
	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("gorm.Open: %v", err)
	}
	return mock, gormDB, func() { _ = sqlDB.Close() }
}

// helpers for building pointer / double-pointer test values
func strPtr(s string) *string       { return &s }
func strPtrPtr(s string) **string   { p := strPtr(s); return &p }
func nilStrPtrPtr() **string        { var p *string; return &p }
func f64Ptr(f float64) *float64     { return &f }
func f64PtrPtr(f float64) **float64 { p := f64Ptr(f); return &p }
func nilF64PtrPtr() **float64       { var p *float64; return &p }
