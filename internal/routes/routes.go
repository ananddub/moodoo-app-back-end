package routes

import (
	_ "moodo/docs"
	"moodo/internal/common/middleware"
	"moodo/internal/config"
	auth_handler "moodo/internal/features/auth/handler"

	"github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

func Setup(app *fiber.App, cfg *config.Config, authHandler *auth_handler.AuthHandler) {
	// Global Middleware
	app.Use(middleware.RateLimiter(cfg.Rate))
	// app.Use(middleware.RequestLogger()) // If we had one

	api := app.Group("/api/v1")

	app.Get("/openapi.json", func(c *fiber.Ctx) error {
		return c.SendFile("docs/openapi3.json")
	})

	app.Get("/reference", func(c *fiber.Ctx) error {
		htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
			SpecURL: "./docs/openapi3.json",
			CustomOptions: scalar.CustomOptions{
				PageTitle: "Moodo API",
			},
			DarkMode: true,
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(htmlContent)
	})

	// Legacy Swagger UI
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Setup all route groups
	SetupAuthRoutes(api, authHandler, cfg)
	SetupMoodRoutes(api)
	SetupDashboardRoutes(api)
}
