package app

import (
	"moodo/internal/common/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func New() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "Moodo API v1.0",
	})

	// Global Middleware
	app.Use(cors.New())
	app.Use(middleware.RequestLogger())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Moodo API is running",
		})
	})

	return app
}
