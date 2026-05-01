package users_http

import (
	"time"

	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

const CacheTTL = 5 * time.Minute

func SetupUserRoutes(api fiber.Router, handler *UserHandler, cfg *config.Config, redis *redis.Client) {
	profile := api.Group("/profile", middleware.Protected(cfg.JWT))

	profile.Get("/",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "USER:PROFILE:{user_id}",
			TTL:        CacheTTL,
		}),
		handler.GetProfile,
	)

	profile.Patch("/",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"USER:PROFILE:{user_id}"},
		}),
		handler.UpdateProfile,
	)

	profile.Post("/avatar/upload-url", handler.GetAvatarUploadURL)

	profile.Get("/avatar",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "USER:AVATAR:{user_id}",
			TTL:        CacheTTL,
		}),
		handler.GetAvatarURL,
	)

	profile.Post("/avatar/confirm",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"USER:PROFILE:{user_id}", "USER:AVATAR:{user_id}"},
		}),
		handler.ConfirmAvatarUpload,
	)

	// Stats endpoint: /api/v1/users/me/stats
	usersMe := api.Group("/users/me", middleware.Protected(cfg.JWT))
	usersMe.Get("/stats", handler.GetStats)
}
