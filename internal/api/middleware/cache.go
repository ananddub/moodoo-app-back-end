package middleware

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type CacheConfig struct {
	Redis      *redis.Client
	KeyPattern string        
	TTL        time.Duration 
}

func Cache(cfg CacheConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Method() != fiber.MethodGet {
			return c.Next()
		}

		cacheKey := buildCacheKey(c, cfg.KeyPattern)

		cached, err := cfg.Redis.Get(c.Context(), cacheKey).Bytes()
		if err == nil {
			c.Set("X-Cache", "HIT")
			c.Set("Content-Type", "application/json")
			return c.Send(cached)
		}

		c.Set("X-Cache", "MISS")

		originalBody := c.Response().Body()

		err = c.Next()
		if err != nil {
			return err
		}

		statusCode := c.Response().StatusCode()
		if statusCode >= 200 && statusCode < 300 {
			responseBody := c.Response().Body()
			if len(responseBody) > 0 && !bytes.Equal(responseBody, originalBody) {
				// Cache the response
				cfg.Redis.Set(c.Context(), cacheKey, responseBody, cfg.TTL)
			}
		}

		return nil
	}
}

func buildCacheKey(c *fiber.Ctx, pattern string) string {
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
