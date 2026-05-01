package notifications_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/openfga/go-sdk/client"
)

func SetupNotificationsRoutes(api fiber.Router, handler *NotificationsHandler, cfg *config.Config, fgaClient *client.OpenFgaClient) {
	notifications := api.Group("/notifications", middleware.Protected(cfg.JWT))

	notifications.Get("/", handler.ListNotifications)
	notifications.Patch("/read-all", handler.MarkAllNotificationsRead)
	notifications.Patch("/:id/read", handler.MarkNotificationRead)
	notifications.Delete("/:id", handler.DeleteNotification)

	// Admin-only broadcast: POST /workspaces/:workspace_id/notifications/broadcast
	ws := api.Group("/workspaces", middleware.Protected(cfg.JWT))
	ws.Post("/:workspace_id/notifications/broadcast",
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:      fgaClient,
			Relation:    "admin",
			ObjectType:  "workspace",
			ParamName:   "workspace_id",
			ParamSource: "param",
		}),
		handler.BroadcastNotification,
	)
}
