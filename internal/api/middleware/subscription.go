package middleware

import (
	"context"
	"encoding/json"
	"time"

	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionCheckConfig struct {
	DB          *pgxpool.Pool
	ParamName   string // name of the workspace ID field (e.g. "id", "workspace_id")
	ParamSource string // "param" (default), "query", or "body"
}

// RequireActiveSubscription blocks the request if the workspace does not have
// an active, non-expired subscription.
func RequireActiveSubscription(cfg SubscriptionCheckConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var workspaceID string
		switch cfg.ParamSource {
		case "query":
			workspaceID = c.Query(cfg.ParamName)
		case "body":
			var bodyMap map[string]interface{}
			if err := json.Unmarshal(c.Body(), &bodyMap); err != nil {
				return sendMiddlewareError(c, errs.NewBadRequestError("Invalid request body", false, nil, nil, nil))
			}
			if v, ok := bodyMap[cfg.ParamName].(string); ok {
				workspaceID = v
			}
		default: // "param"
			workspaceID = c.Params(cfg.ParamName)
		}

		if workspaceID == "" {
			return sendMiddlewareError(c, errs.NewBadRequestError("workspace ID is required", false, nil, nil, nil))
		}

		active, err := hasActiveSubscription(c.Context(), cfg.DB, workspaceID)
		if err != nil {
			return sendMiddlewareError(c, errs.NewInternalServerError().WithMessage("failed to check subscription status"))
		}

		if !active {
			return sendMiddlewareError(c, errs.NewForbiddenError("Workspace does not have an active subscription", false))
		}

		return c.Next()
	}
}

func hasActiveSubscription(ctx context.Context, db *pgxpool.Pool, workspaceID string) (bool, error) {
	query := `SELECT EXISTS(
		SELECT 1 FROM subscriptions
		WHERE workspace_id = $1
		  AND status = 'active'
		  AND expire_date > $2
	)`
	var exists bool
	err := db.QueryRow(ctx, query, workspaceID, time.Now()).Scan(&exists)
	return exists, err
}
