package middlewares

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

// RecoveryMiddleware recovers from panics and converts them to standard errors
func RecoveryMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				requestID := c.Locals("request_id")
				fmt.Printf("[ERROR] Panic Recovered | ID: %v | Panic: %v\n", requestID, r)

				c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":      "error",
					"message":     "internal server error",
					"request_id":  requestID,
					"status_code": fiber.StatusInternalServerError,
				})
			}
		}()

		return c.Next()
	}
}
