package mood_http

import (
	"context"
	"log/slog"
	"strconv"

	"moodo/internal/api/dto"
	"moodo/internal/api/handler"
	mood_dto "moodo/internal/features/mood/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/gofiber/fiber/v2"
)

type MoodService interface {
	SubmitMood(ctx context.Context, userID, workspaceID string, x, y int, tags []string) (*mood_dto.MoodResponse, error)
	GetMyMoodHistory(ctx context.Context, userID, workspaceID string, limit int) ([]mood_dto.MoodResponse, error)
	GetMyMoodDailyBreakdown(ctx context.Context, userID, workspaceID string) ([]mood_dto.DailyBreakdownEntry, error)
	GetWeeklyAnalysis(ctx context.Context, workspaceID, breakdown string) (*mood_dto.MoodAnalysis, error)
	GetMonthlyAnalysis(ctx context.Context, workspaceID, breakdown string) (*mood_dto.MoodAnalysis, error)
}

type MoodHandler struct {
	handler.Base
	service MoodService
}

func NewMoodHandler(service MoodService, log *slog.Logger) *MoodHandler {
	return &MoodHandler{
		Base:    handler.NewBase(log),
		service: service,
	}
}

// SubmitMood godoc
// @Summary Submit a mood entry
// @Tags Mood
// @Accept json
// @Produce json
// @Param id path string true "Workspace ID"
// @Param request body mood_dto.SubmitMoodRequest true "Mood Request"
// @Success 200 {object} dto.Response[mood_dto.MoodResponse]
// @Router /workspaces/{id}/mood [post]
func (h *MoodHandler) SubmitMood(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	workspaceID := c.Params("id")
	if workspaceID == "" {
		return h.SendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	var req mood_dto.SubmitMoodRequest
	if err := h.ParseBody(c, &req); err != nil {
		return err
	}

	if err := h.ValidateStruct(c, req); err != nil {
		return err
	}

	if len(req.Tags) > 5 {
		return h.SendError(c, errs.NewBadRequestError("maximum 5 tags allowed", false, nil, nil, nil))
	}
	for _, tag := range req.Tags {
		if len(tag) > 50 {
			return h.SendError(c, errs.NewBadRequestError("each tag must be 50 characters or fewer", false, nil, nil, nil))
		}
	}

	result, err := h.service.SubmitMood(c.Context(), userID, workspaceID, req.X, req.Y, req.Tags)
	if err != nil {
		return h.HandleServiceError(c, err, "failed to submit mood")
	}

	return c.JSON(dto.Response[mood_dto.MoodResponse]{
		Status:       "success",
		Message:      "mood submitted successfully",
		Successfully: true,
		Data:         result,
	})
}

// GetMyMoodHistory godoc
// @Summary Get my mood history
// @Tags Mood
// @Produce json
// @Param id path string true "Workspace ID"
// @Param limit query int false "Limit (default 50)"
// @Success 200 {object} dto.Response[[]mood_dto.MoodResponse]
// @Router /workspaces/{id}/mood/me [get]
func (h *MoodHandler) GetMyMoodHistory(c *fiber.Ctx) error {
	userID, err := h.GetUserIDString(c)
	if err != nil {
		return err
	}

	workspaceID := c.Params("id")
	if workspaceID == "" {
		return h.SendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	if c.Query("breakdown") == "daily" {
		result, err := h.service.GetMyMoodDailyBreakdown(c.Context(), userID, workspaceID)
		if err != nil {
			return h.HandleServiceError(c, err, "failed to get daily mood breakdown")
		}
		breakdown := mood_dto.MoodHistoryBreakdown{DailyBreakdown: result}
		return c.JSON(dto.Response[mood_dto.MoodHistoryBreakdown]{
			Status:       "success",
			Message:      "daily mood breakdown retrieved successfully",
			Successfully: true,
			Data:         &breakdown,
		})
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	result, err := h.service.GetMyMoodHistory(c.Context(), userID, workspaceID, limit)
	if err != nil {
		return h.HandleServiceError(c, err, "failed to get mood history")
	}

	return c.JSON(dto.Response[[]mood_dto.MoodResponse]{
		Status:       "success",
		Message:      "mood history retrieved successfully",
		Successfully: true,
		Data:         &result,
	})
}

// GetWeeklyAnalysis godoc
// @Summary Get weekly mood analysis for workspace
// @Tags Mood
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} dto.Response[mood_dto.MoodAnalysis]
// @Router /workspaces/{id}/mood/analysis/weekly [get]
func (h *MoodHandler) GetWeeklyAnalysis(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	if workspaceID == "" {
		return h.SendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	result, err := h.service.GetWeeklyAnalysis(c.Context(), workspaceID, c.Query("breakdown"))
	if err != nil {
		return h.HandleServiceError(c, err, "failed to get weekly analysis")
	}

	return c.JSON(dto.Response[mood_dto.MoodAnalysis]{
		Status:       "success",
		Message:      "weekly analysis retrieved successfully",
		Successfully: true,
		Data:         result,
	})
}

// GetMonthlyAnalysis godoc
// @Summary Get monthly mood analysis for workspace
// @Tags Mood
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} dto.Response[mood_dto.MoodAnalysis]
// @Router /workspaces/{id}/mood/analysis/monthly [get]
func (h *MoodHandler) GetMonthlyAnalysis(c *fiber.Ctx) error {
	workspaceID := c.Params("id")
	if workspaceID == "" {
		return h.SendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	result, err := h.service.GetMonthlyAnalysis(c.Context(), workspaceID, c.Query("breakdown"))
	if err != nil {
		return h.HandleServiceError(c, err, "failed to get monthly analysis")
	}

	return c.JSON(dto.Response[mood_dto.MoodAnalysis]{
		Status:       "success",
		Message:      "monthly analysis retrieved successfully",
		Successfully: true,
		Data:         result,
	})
}
