package resource_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
)

func SetupResourceRoutes(api fiber.Router, handler *ResourceHandler, cfg *config.Config, fgaClient *client.OpenFgaClient, redis *redis.Client, db *pgxpool.Pool) {
	resources := api.Group("/resources", middleware.Protected(cfg.JWT))

	// workspace_id is read from JSON body by the FGA middleware.
	resources.Post("/",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:      fgaClient,
			Relation:    "member",
			ObjectType:  "workspace",
			ParamName:   "workspace_id",
			ParamSource: "body",
		}),
		middleware.RequireActiveSubscription(middleware.SubscriptionCheckConfig{
			DB:          db,
			ParamName:   "workspace_id",
			ParamSource: "body",
		}),
		handler.CreateResource,
	)

	// Get by ID: workspace unknown until DB fetch — membership check stays in service.
	resources.Get("/:id", handler.GetResource)

	resources.Get("/",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:      fgaClient,
			Relation:    "member",
			ObjectType:  "workspace",
			ParamName:   "workspace_id",
			ParamSource: "query",
		}),
		middleware.RequireActiveSubscription(middleware.SubscriptionCheckConfig{
			DB:          db,
			ParamName:   "workspace_id",
			ParamSource: "query",
		}),
		handler.ListResources,
	)

	// Update / Delete: creator-only ownership check done in service via DB.
	resources.Patch("/:id", handler.UpdateResource)
	resources.Delete("/:id", handler.DeleteResource)

	// View logging: any authenticated user can record a view (no workspace auth needed).
	resources.Post("/:id/view", handler.LogView)
}
