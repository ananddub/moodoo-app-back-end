package auth_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
)

func SetupAuthRoutes(api fiber.Router, handler *AuthHandler, cfg *config.Config) {
	admin := api.Group("/auth", middleware.AuthRateLimiter(cfg.Rate))
	admin.Post("/admin/signup", handler.AdminSignUp)
	admin.Post("/admin/signin", handler.AdminSignIn)
	admin.Post("/signin", handler.SignIn)
	admin.Post("/verify", handler.Verify)
	admin.Post("/refresh", handler.RefreshToken)
	admin.Post("/logout", handler.Logout)
	admin.Get("/whoami", middleware.Protected(cfg.JWT), handler.WhoAmI)
}
