package support_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
)

func SetupSupportRoutes(api fiber.Router, handler *SupportHandler, cfg *config.Config) {
	support := api.Group("/support", middleware.Protected(cfg.JWT))

	support.Get("/tickets", handler.ListTickets)
	support.Post("/tickets", handler.CreateTicket)
	support.Get("/tickets/:id", handler.GetTicket)
	support.Post("/tickets/:id/reply", handler.ReplyToTicket)
	support.Post("/attachments", handler.UploadAttachment)
}
