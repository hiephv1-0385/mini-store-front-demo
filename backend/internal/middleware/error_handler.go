package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code"`
}

// ErrorHandler returns a global error handling middleware
func ErrorHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()

		if err != nil {
			code := fiber.StatusInternalServerError
			message := "Internal Server Error"
			errorMsg := err.Error()

			// Handle Fiber errors
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				message = e.Message
			}

			// Return error response
			return c.Status(code).JSON(ErrorResponse{
				Error:   message,
				Message: errorMsg,
				Code:    code,
			})
		}

		return nil
	}
}
