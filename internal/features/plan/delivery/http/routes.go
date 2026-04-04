package plan_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
)

func SetupPlanRoutes(api fiber.Router, handler *PlanHandler, cfg *config.Config) {
	plans := api.Group("/plans", middleware.Protected(cfg.JWT))

	plans.Post("/", handler.CreatePlan)
	plans.Get("/", handler.GetAllPlans)
	plans.Get("/:id", handler.GetPlanByID)
	plans.Patch("/:id", handler.UpdatePlan)
}
