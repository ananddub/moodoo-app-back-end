package middleware

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type InvalidateCacheConfig struct {
	Redis    *redis.Client
	Patterns []string // Cache key patterns to invalidate, e.g., "WS:LIST:{user_id}", "WS:MEMBERS:{id}"
}

// InvalidateCache middleware invalidates cache keys after successful mutations
// Runs AFTER the handler completes and only invalidates if response is 2xx
func InvalidateCache(cfg InvalidateCacheConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// First, execute the handler
		err := c.Next()
		if err != nil {
			return err
		}

		// Only invalidate on successful responses (2xx)
		statusCode := c.Response().StatusCode()
		if statusCode >= 200 && statusCode < 300 {
			// Build and delete cache keys
			for _, pattern := range cfg.Patterns {
				key := buildInvalidateKey(c, pattern)
				cfg.Redis.Del(c.Context(), key)
			}
		}

		return nil
	}
}

func buildInvalidateKey(c *fiber.Ctx, pattern string) string {
	key := pattern

	if userID, ok := c.Locals("user_id").(string); ok {
		key = strings.ReplaceAll(key, "{user_id}", userID)
	}

	for _, param := range []string{"id", "userId", "workspaceId"} {
		if val := c.Params(param); val != "" {
			key = strings.ReplaceAll(key, fmt.Sprintf("{%s}", param), val)
		}
	}

	return key
}
