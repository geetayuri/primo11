package middlewares

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
)

// IncomingRequestMiddleware logs incoming requests and sets context
func IncomingRequestMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Generate request ID
		requestID := fmt.Sprintf("%d-%s", time.Now().UnixNano(), c.IP())
		c.Locals("request_id", requestID)

		// Log incoming request at INFO level
		fmt.Printf("[INFO] Incoming Request | ID: %s | Method: %s | Path: %s | IP: %s\n",
			requestID,
			c.Method(),
			c.Path(),
			c.IP(),
		)

		// Log request payload if exists
		if c.Method() != "GET" && c.Method() != "DELETE" {
			bodyArray := c.Body()
			if len(bodyArray) > 0 {
				fmt.Printf("[INFO] Request Payload | ID: %s | Body: %s\n", requestID, string(bodyArray))
			}
		}

		// Continue to next handler
		return c.Next()
	}
}
