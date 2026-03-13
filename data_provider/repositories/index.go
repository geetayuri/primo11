package repositories

import (
	"github.com/geetayuri/primo11/pkg/databases/gorm"
)

// Repositories holds all repository instances
type Repositories struct {
	ProductRepository *Repository
	CommonRepository  *CommonRepository
}

// NewRepositories initializes all repositories
func NewRepositories(gormDB *gorm.GormDB) *Repositories {
	return &Repositories{
		ProductRepository: NewProductRepository(gormDB),
		CommonRepository:  NewCommonRepository(),
	}
}
