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

const (
	HistoryCacheTTL = 2 * time.Minute
	WeeklyCacheTTL  = 5 * time.Minute
	MonthlyCacheTTL = 10 * time.Minute
)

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

	// Submit mood - invalidates all mood caches for workspace
	memberMood.Post("/",
		middleware.InvalidateCache(middleware.InvalidateCacheConfig{
			Redis:    redis,
			Patterns: []string{"MOOD:HISTORY:{id}:{user_id}", "MOOD:WEEKLY:{id}", "MOOD:MONTHLY:{id}"},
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

	// Weekly analysis - cached per workspace
	adminMood.Get("/weekly",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "MOOD:WEEKLY:{id}",
			TTL:        WeeklyCacheTTL,
		}),
		handler.GetWeeklyAnalysis,
	)

	// Monthly analysis - cached per workspace with longer TTL
	adminMood.Get("/monthly",
		middleware.Cache(middleware.CacheConfig{
			Redis:      redis,
			KeyPattern: "MOOD:MONTHLY:{id}",
			TTL:        MonthlyCacheTTL,
		}),
		handler.GetMonthlyAnalysis,
	)
}
