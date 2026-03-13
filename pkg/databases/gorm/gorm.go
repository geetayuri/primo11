package gorm

import (
	"fmt"

	dataprovidermodels "github.com/geetayuri/primo11/data_provider/models"
	"gorm.io/driver/postgres"
	gormlib "gorm.io/gorm"
)

// IDatabase defines the factory interface for database operations
type IDatabase interface {
	// Query operations
	FindAll(dest interface{}, conds ...interface{}) *gormlib.DB
	FindOne(dest interface{}, conds ...interface{}) *gormlib.DB
	Create(value interface{}) *gormlib.DB
	Update(value interface{}, conds ...interface{}) *gormlib.DB
	Delete(value interface{}, conds ...interface{}) *gormlib.DB
	
	// Connection management
	GetDB() *gormlib.DB
	Close() error
	Health() error
}

// GormDB wraps the gorm.DB instance with factory pattern
type GormDB struct {
	db *gormlib.DB
}

// NewGormDB creates a new instance of GormDB
func NewGormDB(dsn string) (*GormDB, error) {
	db, err := gormlib.Open(postgres.Open(dsn), &gormlib.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(&dataprovidermodels.Product{}); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate: %w", err)
	}

	return &GormDB{
		db: db,
	}, nil
}

// FindAll retrieves multiple records
func (g *GormDB) FindAll(dest interface{}, conds ...interface{}) *gormlib.DB {
	return g.db.Find(dest, conds...)
}

// FindOne retrieves a single record
func (g *GormDB) FindOne(dest interface{}, conds ...interface{}) *gormlib.DB {
	return g.db.First(dest, conds...)
}

// Create creates a new record
func (g *GormDB) Create(value interface{}) *gormlib.DB {
	return g.db.Create(value)
}

// Update updates records
func (g *GormDB) Update(value interface{}, conds ...interface{}) *gormlib.DB {
	return g.db.Model(value).Updates(value)
}

// Delete deletes records
func (g *GormDB) Delete(value interface{}, conds ...interface{}) *gormlib.DB {
	return g.db.Delete(value, conds...)
}

// GetDB returns the gorm.DB instance for advanced queries
func (g *GormDB) GetDB() *gormlib.DB {
	return g.db
}

// Close closes the database connection
func (g *GormDB) Close() error {
	sqlDB, err := g.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Health checks the database connection
func (g *GormDB) Health() error {
	sqlDB, err := g.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
