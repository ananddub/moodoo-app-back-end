package app

import (
	"fmt"
	"moodo/internal/api/handler"
	"moodo/internal/api/middleware"
	"moodo/internal/pkg/utils"

	"github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func New() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "Moodo API v1.0",
		ErrorHandler: handler.AppErrorHandler,
	})

	app.Use(cors.New())
	app.Use(middleware.RequestLogger())
	app.Get("/scalar", scalarHandler())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Moodo API is running",
		})
	})

	return app
}

func scalarHandler() fiber.Handler {
	root := utils.RootPath()
	return func(c *fiber.Ctx) error {
		htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
			SpecURL: root + "/docs/openapi3.json",
			CustomOptions: scalar.CustomOptions{
				PageTitle: "Moodo API v1.0",
			},
			DarkMode: true,
		})
		if err != nil {
			fmt.Printf("%v", err)
		}
		return c.Type("html").SendString(htmlContent)
	}

}
