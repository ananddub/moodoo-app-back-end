package app

import (
	"moodo/gen/sqlc"
	"moodo/internal/config"
	auth_http "moodo/internal/features/auth/delivery/http"
	mood_http "moodo/internal/features/mood/delivery/http"
	notifications_http "moodo/internal/features/notifications/delivery/http"
	reflections_http "moodo/internal/features/reflections/delivery/http"
	plan_http "moodo/internal/features/plan/delivery/http"
	resource_http "moodo/internal/features/resource/delivery/http"
	support_http "moodo/internal/features/support/delivery/http"
	payment_http "moodo/internal/features/subscription/delivery/http"
	users_http "moodo/internal/features/users/delivery/http"
	workspace_http "moodo/internal/features/workspace/delivery/http"

	"github.com/gofiber/fiber/v2"
)

func Wire(app *fiber.App, deps *Dependencies, cfg *config.Config) {
	queries := sqlc.New(deps.DB)
	authHandler := NewAuthHandler(deps, queries, cfg)
	wsHandler := NewWorkspaceHandler(deps, queries, cfg)
	moodHandler := NewMoodHandler(deps, queries)
	userHandler := NewUserHandler(deps, queries)
	resourceHandler := NewResourceHandler(deps, queries)
	paymentHandler := NewPaymentHandler(deps, queries, cfg)
	planHandler := NewPlanHandler(deps, queries)
	supportHandler := NewSupportHandler(deps, queries)
	notificationsHandler := NewNotificationsHandler(deps, queries)
	reflectionsHandler := NewReflectionsHandler(deps, queries)

	api := app.Group("/api/v1")
	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, deps.OpenFGA, deps.Redis)
	mood_http.SetupMoodRoutes(api, moodHandler, cfg, deps.OpenFGA, deps.Redis, deps.DB)
	users_http.SetupUserRoutes(api, userHandler, cfg, deps.Redis)
	resource_http.SetupResourceRoutes(api, resourceHandler, cfg, deps.OpenFGA, deps.Redis, deps.DB)
	payment_http.SetupPaymentRoutes(api, paymentHandler, cfg, deps.Redis)
	plan_http.SetupPlanRoutes(api, planHandler, cfg)
	support_http.SetupSupportRoutes(api, supportHandler, cfg)
	notifications_http.SetupNotificationsRoutes(api, notificationsHandler, cfg, deps.OpenFGA)
	reflections_http.SetupReflectionsRoutes(api, reflectionsHandler, cfg)
}
