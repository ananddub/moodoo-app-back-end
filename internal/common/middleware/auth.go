package middleware

import (
	"log/slog"
	"moodo/internal/common/error/errs"
	"moodo/internal/common/jwt"
	"moodo/internal/config"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func Protected(cfg config.JWTConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Missing Authorization header", false))
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return sendMiddlewareError(c, errs.NewUnauthorizedError("Invalid token format", false))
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

func sendMiddlewareError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(fiber.Map{
		"status":       "error",
		"message":      httpErr.Message,
		"successfully": false,
		"error":        httpErr,
	})
}
