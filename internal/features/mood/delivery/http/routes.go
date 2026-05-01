package mood_http

import (
	"time"

	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openfga/go-sdk/client"
	"github.com/redis/go-redis/v9"
)

const HistoryCacheTTL = 2 * time.Minute

func SetupMoodRoutes(api fiber.Router, handler *MoodHandler, cfg *config.Config, fgaClient *client.OpenFgaClient, redis *redis.Client, db *pgxpool.Pool) {
	memberMood := api.Group("/workspaces/:id/mood",
		middleware.Protected(cfg.JWT),
		middleware.AuthRateLimiter(cfg.Rate),
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		middleware.RequireActiveSubscription(middleware.SubscriptionCheckConfig{
			DB:        db,
			ParamName: "id",
		}),
	)

	// Submit mood - invalidates mood caches for workspace
	memberMood.Post("/",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"MOOD:HISTORY:{id}:{user_id}"},
		}),
		handler.SubmitMood,
	)

	// Get my mood history - cached per user per workspace
	memberMood.Get("/me",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "MOOD:HISTORY:{id}:{user_id}",
			TTL:        HistoryCacheTTL,
		}),
		handler.GetMyMoodHistory,
	)

	// Personal mood analysis — same can_view permission as /me
	memberMood.Get("/me/analysis", handler.GetMyAnalysis)

	adminMood := api.Group("/workspaces/:id/mood/analysis",
		middleware.Protected(cfg.JWT),
		middleware.AuthRateLimiter(cfg.Rate),
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view_analysis",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
		middleware.RequireActiveSubscription(middleware.SubscriptionCheckConfig{
			DB:        db,
			ParamName: "id",
		}),
	)

	// Flexible team analysis — ?days=7, ?days=30, ?days=0 (all time)
	adminMood.Get("", handler.GetAnalysis)
}
