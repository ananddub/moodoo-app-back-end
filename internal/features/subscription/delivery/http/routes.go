package payment_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func SetupPaymentRoutes(api fiber.Router, handler *PaymentHandler, cfg *config.Config, redis *redis.Client) {
	// Unprotected: download endpoint uses short-lived token in query param
	api.Get("/subscriptions/:id/invoice/download", handler.DownloadInvoice)

	subs := api.Group("/subscriptions", middleware.Protected(cfg.JWT))
	subs.Post("/", handler.CreateSubscription)
	subs.Get("/me", handler.GetMySubscriptions)
	subs.Get("/:id", handler.GetSubscriptionByID)
	subs.Get("/:id/details", handler.GetSubscriptionWithPlan)
	subs.Get("/:id/status", handler.GetSubscriptionStatus)
	subs.Get("/:id/invoice", handler.GetInvoice)
	subs.Get("/workspace/:workspace_id", handler.GetActiveSubscriptionByWorkspaceID)
	subs.Post("/:id/cancel", handler.CancelSubscription)
	subs.Post("/:id/verify", handler.VerifySubscriptionPayment)
}
