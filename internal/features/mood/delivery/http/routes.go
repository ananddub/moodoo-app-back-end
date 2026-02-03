package mood_http

import (
	"moodo/internal/api/middleware"
	"moodo/internal/config"

	"github.com/gofiber/fiber/v2"
	"github.com/openfga/go-sdk/client"
)

func SetupMoodRoutes(api fiber.Router, handler *MoodHandler, cfg *config.Config, fgaClient *client.OpenFgaClient) {
	// Member routes - submit mood and view own history (can_view permission)
	memberMood := api.Group("/workspaces/:id/mood",
		middleware.Protected(cfg.JWT),
		middleware.AuthRateLimiter(cfg.Rate),
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
	)

	memberMood.Post("/", handler.SubmitMood)
	memberMood.Get("/me", handler.GetMyMoodHistory)

	// Admin routes - analysis endpoints (can_view_analysis permission)
	adminMood := api.Group("/workspaces/:id/mood/analysis",
		middleware.Protected(cfg.JWT),
		middleware.AuthRateLimiter(cfg.Rate),
		middleware.FgaCheck(middleware.FgaCheckConfig{
			Client:     fgaClient,
			Relation:   "can_view_analysis",
			ObjectType: "workspace",
			ParamName:  "id",
		}),
	)

	adminMood.Get("/weekly", handler.GetWeeklyAnalysis)
	adminMood.Get("/monthly", handler.GetMonthlyAnalysis)
}
