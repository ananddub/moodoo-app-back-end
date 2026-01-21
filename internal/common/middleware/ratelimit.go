package middleware

import (
	"log/slog"
	"moodo/internal/common/error/errs"
	"moodo/internal/config"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimiter creates a new rate limiter middleware.
func RateLimiter(cfg config.RateConfig) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        cfg.Limit.Requests,
		Expiration: cfg.Limit.Window,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			slog.Warn("Rate limit exceeded", "ip", c.IP())
			return sendMiddlewareError(c, errs.NewTooManyRequestsError("Too many requests, please try again later.", false))
		},
	})
}

// Specific limiter for Auth routes (stricter)
func AuthRateLimiter(cfg config.RateConfig) fiber.Handler {
	// Example: 5 requests per minute for auth/login endpoints to prevent brute force
	// If the config passed is generic, we might want to override or have a specific config.
	// For now, we use a hardcoded safer default for auth if desired, or just use the passed config.
	// Let's use a stricter default for Auth if not configured explicitly.

	limit := 5
	window := 1 * time.Minute

	if cfg.Limit.Requests > 0 {
		// If user provided config, use it (or maybe scale it down?)
		// For simplicity, let's just use the passed config but ensure it's not too loose?
		// Actually, let's keep it simple: Use the passed config but allow distinct instance.
		limit = cfg.Limit.Requests
		window = cfg.Limit.Window
	}

	return limiter.New(limiter.Config{
		Max:        limit,
		Expiration: window,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			slog.Warn("Auth rate limit exceeded", "ip", c.IP())
			return sendMiddlewareError(c, errs.NewTooManyRequestsError("Too many login attempts, please try again later.", false))
		},
	})
}
