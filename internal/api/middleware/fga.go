package middleware

import (
	"fmt"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/openfga/go-sdk/client"
)

type FgaCheckConfig struct {
	Client     *client.OpenFgaClient
	Relation   string
	ObjectType string
	ParamName  string
}

func FgaCheck(cfg FgaCheckConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("user_id").(string)

		if !ok || userID == "" {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("User not authenticated", false))
		}

		objectID := c.Params(cfg.ParamName)
		if objectID == "" {
			return sendMiddlewareError(c, errs.NewBadRequestError("Object ID missing", false, nil, nil, nil))
		}

		user := fmt.Sprintf("user:%s", userID)
		object := fmt.Sprintf("%s:%s", cfg.ObjectType, objectID)

		body := client.ClientCheckRequest{
			User:     user,
			Relation: cfg.Relation,
			Object:   object,
		}

		result, err := cfg.Client.Check(c.Context()).Body(body).Execute()
		if err != nil {
			return sendMiddlewareError(c, errs.NewInternalServerError())
		}

		if result.GetAllowed() {
			return c.Next()
		}

		return sendMiddlewareError(c, errs.NewForbiddenError("Access denied", false))
	}
}
