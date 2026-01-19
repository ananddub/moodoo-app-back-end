package routes

import (
	"github.com/gofiber/fiber/v2"
)

func SetupMoodRoutes(api fiber.Router) {
	mood := api.Group("/mood")
	
	mood.Post("/submit", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Submit mood endpoint"})
	})
	
	mood.Get("/history", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Mood history endpoint"})
	})
}
