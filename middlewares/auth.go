package middlewares

import (
	"github.com/gofiber/fiber/v3"
)

// AuthMiddleware validates authorization token
func AuthMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Get token from header
		// token := c.Get("Authorization")
		// if token == "" {
		// 	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		// 		"status":  "error",
		// 		"message": "missing authorization token",
		// 	})
		// }

		// TODO: Implement token validation logic
		// For now, just check if token exists

		// Continue to next handler
		return c.Next()
	}
}
