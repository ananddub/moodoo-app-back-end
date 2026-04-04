package middleware

import (
	"moodo/internal/api/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
)

func sendMiddlewareError(c *fiber.Ctx, err error) error {
	apiErr, ok := err.(*errs.HTTPError)
	if !ok {
		apiErr = errs.NewInternalServerError()
	}

	return c.Status(apiErr.Status).JSON(dto.Response[any]{
		Status:       "error",
		Message:      apiErr.Message,
		Successfully: false,
		Error:        apiErr,
	})
}
