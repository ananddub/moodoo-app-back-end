package routes

import (
	auth_handler "moodo/internal/features/auth/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupAuthRoutes(api fiber.Router, handler *auth_handler.AuthHandler) {
	auth := api.Group("/auth")
	auth.Post("/signup", handler.SignUp)
	auth.Post("/signin", handler.SignIn)
	auth.Post("/verify", handler.Verify)
	auth.Post("/refresh", handler.RefreshToken)
	auth.Post("/logout", handler.Logout)
}
