package reflections_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
)

func SetupReflectionsRoutes(api fiber.Router, handler *ReflectionsHandler, cfg *config.Config) {
	r := api.Group("/users/me/reflections", middleware.Protected(cfg.JWT))

	r.Post("/", handler.CreateReflection)
	r.Get("/", handler.ListReflections)
	r.Delete("/:id", handler.DeleteReflection)
}
