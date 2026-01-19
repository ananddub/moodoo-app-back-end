package routes

import (
	"github.com/gofiber/fiber/v2"
)

func SetupDashboardRoutes(api fiber.Router) {
	dashboard := api.Group("/dashboard")
	
	dashboard.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Dashboard endpoint"})
	})
}
