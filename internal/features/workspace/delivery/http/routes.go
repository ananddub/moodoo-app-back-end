package workspace_http

import (
	"time"

	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
)

const CacheTTL = 5 * time.Minute

func SetupWorkspaceRoutes(api fiber.Router, handler *WorkspaceHandler, cfg *config.Config, fgaClient *client.OpenFgaClient, redis *redis.Client) {
	ws := api.Group("/workspaces", middleware.Protected(cfg.JWT), middleware.AuthRateLimiter(cfg.Rate))

	ws.Post("/",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"WS:LIST:{user_id}"},
		}),
		handler.Create,
	)

	ws.Get("/",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "WS:LIST:{user_id}",
			TTL:        CacheTTL,
		}),
		handler.ListWorkspaces,
	)

	ws.Get("/invitations",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "WS:INVITES:{user_id}",
			TTL:        CacheTTL,
		}),
		handler.GetPendingInvitations,
	)

	ws.Post("/:id/invitations/accept",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"WS:MEMBERS:{id}", "WS:INVITES:{user_id}", "WS:LIST:{user_id}", "WS:DETAIL:{id}"},
		}),
		handler.AcceptInvitation,
	)

	ws.Post("/:id/invitations/reject",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"WS:INVITES:{user_id}", "WS:MEMBERS:{id}", "WS:DETAIL:{id}"},
		}),
		handler.RejectInvitation,
	)

	ws.Get("/:id",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "WS:DETAIL:{id}",
			TTL:        CacheTTL,
		}),
		handler.GetDetails,
	)

	ws.Get("/:id/members",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "WS:MEMBERS:{id}",
			TTL:        CacheTTL,
		}),
		handler.ListMembers,
	)

	ws.Post("/:id/members",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_invite",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"WS:MEMBERS:{id}", "WS:DETAIL:{id}"},
		}),
		handler.InviteMembers,
	)

	ws.Patch("/:id",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:      fgaClient,
			Relation:    "admin",
			ObjectType:  "workspace",
			ParamName:   "id",
			ParamSource: "param",
		}),
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"WS:DETAIL:{id}", "WS:LIST:{user_id}"},
		}),
		handler.UpdateWorkspace,
	)

	ws.Delete("/:id/members/:userId",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_remove",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"WS:MEMBERS:{id}", "WS:DETAIL:{id}"},
		}),
		handler.RemoveMember,
	)
}
