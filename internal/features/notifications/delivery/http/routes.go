package notifications_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
)

func SetupNotificationsRoutes(api fiber.Router, handler *NotificationsHandler, cfg *config.Config) {
	notifications := api.Group("/notifications", middleware.Protected(cfg.JWT))

	notifications.Get("/", handler.ListNotifications)
	notifications.Patch("/read-all", handler.MarkAllNotificationsRead)
	notifications.Patch("/:id/read", handler.MarkNotificationRead)
	notifications.Delete("/:id", handler.DeleteNotification)
}
