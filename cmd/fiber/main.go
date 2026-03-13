package main

import (
	"fmt"
	"log"

	"github.com/geetayuri/primo11/configs"
	"github.com/geetayuri/primo11/controllers/route"
	commonservice "github.com/geetayuri/primo11/core/common/service"
	"github.com/geetayuri/primo11/core/products/service"
	"github.com/geetayuri/primo11/data_provider/repositories"
	"github.com/geetayuri/primo11/middlewares"
	"github.com/geetayuri/primo11/pkg/databases/gorm"
	"github.com/geetayuri/primo11/utils/validation"

	"github.com/gofiber/fiber/v3"
)

func main() {
	cfg := configs.Init()

	gormDB, err := gorm.NewGormDB(cfg.Database.DSN())
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer gormDB.Close()

	if err := gormDB.Health(); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	repos := repositories.NewRepositories(gormDB)

	app := fiber.New(fiber.Config{
		AppName:         "Application v1.0.0",
		StructValidator: validation.NewStructValidator(),
	})

	setupMiddlewares(app)
	setupRoutes(app, repos)
	setupSwagger(app)

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func setupMiddlewares(app *fiber.App) {
	app.Use(middlewares.RecoveryMiddleware())
	app.Use(middlewares.IncomingRequestMiddleware())
	app.Use(middlewares.ErrorResponseMiddleware())
}

func setupRoutes(app *fiber.App, repos *repositories.Repositories) {
	productSvc := service.NewProductService(repos.ProductRepository)
	route.NewProductsRoute(productSvc).RegisterProductsRoutes(app)

	commonSvc := commonservice.NewCommonService(repos.CommonRepository)
	route.NewCommonRoute(commonSvc).RegisterCommonRoutes(app)
}

func setupSwagger(app *fiber.App) {
	app.Get("/api-docs", func(c fiber.Ctx) error {
		return c.SendFile("./docs/swagger/swagger.json")
	})
}
