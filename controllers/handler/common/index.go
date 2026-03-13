package handler

import (
	"github.com/geetayuri/primo11/core/common/service"
)

// CommonHandler handles all common-group HTTP requests.
type CommonHandler struct {
	Service *service.CommonService
}

// NewCommonHandler creates a new CommonHandler instance.
func NewCommonHandler(svc *service.CommonService) *CommonHandler {
	return &CommonHandler{Service: svc}
}