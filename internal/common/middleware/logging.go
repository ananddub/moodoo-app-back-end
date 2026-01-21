package middleware

import (
	"moodo/internal/common/logger"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		rid := c.Get(fiber.HeaderXRequestID)
		if rid == "" {
			rid = uuid.New().String()
			c.Set(fiber.HeaderXRequestID, rid)
		}

		err := c.Next()

		latency := time.Since(start)

		status := c.Response().StatusCode()
		level := "info"
		if status >= 500 {
			level = "error"
		} else if status >= 400 {
			level = "warn"
		}

		LogFields := []any{
			"status", status,
			"method", c.Method(),
			"path", c.Path(),
			"ip", c.IP(),
			"latency", latency,
			"request_id", rid,
		}

		if err != nil {
			LogFields = append(LogFields, "error", err.Error())
		}

		switch level {
		case "error":
			logger.Error("Request completed", LogFields...)
		case "warn":
			logger.Warn("Request completed", LogFields...)
		default:
			logger.Info("Request completed", LogFields...)
		}

		return err
	}
}
