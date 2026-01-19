package routes

import (
	_ "moodo/docs"

	"github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

func Setup(app *fiber.App) {
	api := app.Group("/api/v1")

	app.Get("/openapi.json", func(c *fiber.Ctx) error {
		return c.SendFile("docs/openapi3.json")
	})

	app.Get("/reference", func(c *fiber.Ctx) error {
		htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
			SpecURL: "./docs/openapi3.json",
			CustomOptions: scalar.CustomOptions{
				PageTitle: "Simple API",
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
	SetupMoodRoutes(api)
	SetupDashboardRoutes(api)
}
