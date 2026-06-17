package middleware

import (
	"app/internal/validation"
	"fmt"

	"github.com/gofiber/fiber/v3"
)

func ValidateBody(factory func() interface{}) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := factory()

		if err := c.Bind().Body(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("JSON parsing error: %v", err),
			})
		}

		if err := validation.Validate.Struct(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("Validation error: %v", err),
			})
		}

		c.Locals("validatedBody", req)

		return c.Next()
	}
}
