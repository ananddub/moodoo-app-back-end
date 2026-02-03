package middleware

import (
	"log/slog"
	"moodo/internal/config"
	"moodo/internal/pkg/errors/errs"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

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

func AuthRateLimiter(cfg config.RateConfig) fiber.Handler {

	limit := 5
	window := 1 * time.Minute

	if cfg.Limit.Requests > 0 && cfg.Limit.Window > 0 {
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
