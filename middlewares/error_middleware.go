package middlewares

import (
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v3"
)

// ErrorResponseMiddleware handles error response formatting
func ErrorResponseMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Call next handler
		err := c.Next()

		if err != nil {
			// Log error at ERROR level
			requestID := c.Locals("request_id")
			fmt.Printf("[ERROR] System Error | ID: %v | Error: %s\n", requestID, err.Error())

			// Type assert to fiber.Error for status code
			var statusCode int = fiber.StatusInternalServerError
			var message string = "internal server error"

			if fiberErr, ok := err.(*fiber.Error); ok {
				statusCode = fiberErr.Code
				message = fiberErr.Message
			}

			return c.Status(statusCode).JSON(fiber.Map{
				"status":      "error",
				"message":     message,
				"request_id":  requestID,
				"status_code": statusCode,
			})
		}

		// Log success response at INFO level
		requestID := c.Locals("request_id")
		statusCode := c.Response().StatusCode()

		// Log response
		var responseBody map[string]interface{}
		if err := json.Unmarshal(c.Response().Body(), &responseBody); err == nil {
			fmt.Printf("[INFO] Success Response | ID: %v | Status: %d | Response: %v\n",
				requestID, statusCode, responseBody)
		} else {
			fmt.Printf("[INFO] Success Response | ID: %v | Status: %d\n", requestID, statusCode)
		}

		return nil
	}
}
