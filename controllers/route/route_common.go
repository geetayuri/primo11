package route

import (
	handler "github.com/geetayuri/primo11/controllers/handler/common"
	"github.com/geetayuri/primo11/core/common/service"
	"github.com/gofiber/fiber/v3"
)

// CommonRoute handles all common-group routes.
type CommonRoute struct {
	handler *handler.CommonHandler
}

// NewCommonRoute creates a new CommonRoute instance wired to the given service.
func NewCommonRoute(svc *service.CommonService) *CommonRoute {
	return &CommonRoute{
		handler: handler.NewCommonHandler(svc),
	}
}

// RegisterCommonRoutes registers all common routes to the Fiber app.
func (r *CommonRoute) RegisterCommonRoutes(app *fiber.App) {
	app.Post("/sorting", r.handler.SortingCommon)
}
