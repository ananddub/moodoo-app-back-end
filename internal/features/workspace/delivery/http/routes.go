package workspace_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/openfga/go-sdk/client"
)

func SetupWorkspaceRoutes(api fiber.Router, handler *WorkspaceHandler, cfg *config.Config, fgaClient *client.OpenFgaClient) {
	ws := api.Group("/workspaces", middleware.Protected(cfg.JWT), middleware.AuthRateLimiter(cfg.Rate))

	ws.Post("/", handler.Create)
	ws.Get("/", handler.ListWorkspaces)
	ws.Get("/invitations", handler.GetPendingInvitations)
	ws.Post("/:id/invitations/accept", handler.AcceptInvitation)
	ws.Post("/:id/invitations/reject", handler.RejectInvitation)

	ws.Get("/:id",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		handler.GetDetails,
	)

	ws.Post("/:id/members",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_invite",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		handler.InviteMembers,
	)

	ws.Delete("/:id/members/:userId",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_remove",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		handler.RemoveMember,
	)

}
