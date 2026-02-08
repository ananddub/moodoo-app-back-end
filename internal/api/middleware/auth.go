package middleware

import (
	"log/slog"
	"moodo/internal/config"
	"moodo/internal/pkg/errors/errs"
	"moodo/internal/pkg/jwt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func Protected(cfg config.JWTConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Missing Authorization header", false))
		}
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Invalid token format", false))
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Missing token", false))
		}

		claims, err := jwt.ValidateToken(tokenString, cfg.Secret)
		if err != nil {
			slog.Warn("Middleware: Invalid token", "error", err)
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Invalid or expired token", false))
		}

		tokenType, ok := claims["type"].(string)
		if !ok || tokenType != "access" {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Invalid token type", false))
		}

		userID, ok := claims["user_id"].(string)
		if !ok {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Invalid token claims", false))
		}

		c.Locals("user_id", userID)
		return c.Next()
	}
}
