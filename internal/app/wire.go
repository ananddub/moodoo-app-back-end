package app

import (
	"moodo/gen/sqlc"
	"moodo/internal/config"
	auth_http "moodo/internal/features/auth/delivery/http"
	mood_http "moodo/internal/features/mood/delivery/http"
	resource_http "moodo/internal/features/resource/delivery/http"
	users_http "moodo/internal/features/users/delivery/http"
	workspace_http "moodo/internal/features/workspace/delivery/http"

	"github.com/gofiber/fiber/v2"
)

func Wire(app *fiber.App, deps *Dependencies, cfg *config.Config) {
	queries := sqlc.New(deps.DB)
	authHandler := NewAuthHandler(deps, queries, cfg)
	wsHandler := NewWorkspaceHandler(deps, queries)
	moodHandler := NewMoodHandler(deps, queries)
	userHandler := NewUserHandler(deps, queries)
	resourceHandler := NewResourceHandler(deps, queries)

	api := app.Group("/api/v1")
	auth_http.SetupAuthRoutes(api, authHandler, cfg)
	workspace_http.SetupWorkspaceRoutes(api, wsHandler, cfg, deps.OpenFGA, deps.Redis)
	mood_http.SetupMoodRoutes(api, moodHandler, cfg, deps.OpenFGA, deps.Redis)
	users_http.SetupUserRoutes(api, userHandler, cfg, deps.Redis)
	resource_http.SetupResourceRoutes(api, resourceHandler, cfg, deps.OpenFGA, deps.Redis)
}
