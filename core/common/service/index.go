package service

import (
	"github.com/geetayuri/primo11/data_provider/repositories"
)

// CommonService handles business logic for products
type CommonService struct {
	repository repositories.ICommonRepository
}

// NewCommonService creates a new instance of CommonService
func NewCommonService(repository repositories.ICommonRepository) *CommonService {
	return &CommonService{
		repository: repository,
	}
}
