package routes

import (
	"moodo/internal/common/middleware"
	"moodo/internal/config"
	auth_handler "moodo/internal/features/auth/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupAuthRoutes(api fiber.Router, handler *auth_handler.AuthHandler, cfg *config.Config) {
	auth := api.Group("/auth", middleware.AuthRateLimiter(cfg.Rate))
	auth.Post("/signup", handler.SignUp)
	auth.Post("/signin", handler.SignIn)
	auth.Post("/verify", handler.Verify)
	auth.Post("/refresh", handler.RefreshToken)
	auth.Post("/logout", handler.Logout)
	auth.Get("/whoami", middleware.Protected(cfg.JWT), handler.WhoAmI)
}
