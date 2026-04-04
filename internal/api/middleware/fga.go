package middleware

import (
	"encoding/json"
	"fmt"
	"strings"

	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/openfga/go-sdk/client"
)

type FgaCheckConfig struct {
	Client      *client.OpenFgaClient
	Relation    string
	ObjectType  string
	ParamName   string
	ParamSource string // "param", "query", "body"
}

// normalizeUUID strips dashes from a UUID string so it matches the hex-no-dashes
// format used when writing FGA tuples (e.g. "550e8400-e29b-..." → "550e8400e29b...").
func normalizeUUID(s string) string {
	return strings.ReplaceAll(s, "-", "")
}

func FgaCheck(cfg FgaCheckConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("user_id").(string)
		if !ok || userID == "" {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("User not authenticated", false))
		}

		var objectID string
		switch cfg.ParamSource {
		case "query":
			objectID = c.Query(cfg.ParamName)
		case "body":
			// Parse only the needed field from the JSON body without consuming it.
			var bodyMap map[string]interface{}
			if err := json.Unmarshal(c.Body(), &bodyMap); err != nil {
				return sendMiddlewareError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
			}
			if v, ok := bodyMap[cfg.ParamName].(string); ok {
				objectID = v
			}
		default: // "param"
			objectID = c.Params(cfg.ParamName)
		}

		if objectID == "" {
			return sendMiddlewareError(c, errs.NewBadRequestError(fmt.Sprintf("%s is required", cfg.ParamName), false, nil, nil, nil))
		}

		// Normalize UUIDs: FGA tuples use hex-no-dashes format.
		user := fmt.Sprintf("user:%s", normalizeUUID(userID))
		object := fmt.Sprintf("%s:%s", cfg.ObjectType, normalizeUUID(objectID))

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
