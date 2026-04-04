package mood_http

import (
	"context"
	"log/slog"
	"strconv"

	"moodo/internal/api/dto"
	mood_dto "moodo/internal/features/mood/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type MoodService interface {
	SubmitMood(ctx context.Context, userID, workspaceID string, x, y int) (*mood_dto.MoodResponse, error)
	GetMyMoodHistory(ctx context.Context, userID, workspaceID string, limit int) ([]mood_dto.MoodResponse, error)
	GetWeeklyAnalysis(ctx context.Context, workspaceID string) (*mood_dto.MoodAnalysis, error)
	GetMonthlyAnalysis(ctx context.Context, workspaceID string) (*mood_dto.MoodAnalysis, error)
}

type MoodHandler struct {
	service  MoodService
	validate *validator.Validate
	log      *slog.Logger
}

func NewMoodHandler(service MoodService, log *slog.Logger) *MoodHandler {
	return &MoodHandler{
		service:  service,
		validate: validator.New(),
		log:      log,
	}
}

func (h *MoodHandler) sendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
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
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return h.sendError(c, errs.NewUnauthorizedError("unauthorized", false))
	}

	workspaceID := c.Params("id")
	if workspaceID == "" {
		return h.sendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	var req mood_dto.SubmitMoodRequest
	if err := c.BodyParser(&req); err != nil {
		return h.sendError(c, errs.NewBadRequestError("invalid request body", false, nil, nil, nil))
	}

	if err := h.validate.Struct(req); err != nil {
		return h.sendError(c, errs.ValidationError(err))
	}

	result, err := h.service.SubmitMood(c.Context(), userID, workspaceID, req.X, req.Y)
	if err != nil {
		h.log.Error("failed to submit mood", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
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
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return h.sendError(c, errs.NewUnauthorizedError("unauthorized", false))
	}

	workspaceID := c.Params("id")
	if workspaceID == "" {
		return h.sendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	result, err := h.service.GetMyMoodHistory(c.Context(), userID, workspaceID, limit)
	if err != nil {
		h.log.Error("failed to get mood history", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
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
		return h.sendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	result, err := h.service.GetWeeklyAnalysis(c.Context(), workspaceID)
	if err != nil {
		h.log.Error("failed to get weekly analysis", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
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
		return h.sendError(c, errs.NewBadRequestError("workspace id required", false, nil, nil, nil))
	}

	result, err := h.service.GetMonthlyAnalysis(c.Context(), workspaceID)
	if err != nil {
		h.log.Error("failed to get monthly analysis", "error", err)
		return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
	}

	return c.JSON(dto.Response[mood_dto.MoodAnalysis]{
		Status:       "success",
		Message:      "monthly analysis retrieved successfully",
		Successfully: true,
		Data:         result,
	})
}
