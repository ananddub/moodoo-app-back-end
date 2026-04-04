package plan_http

import (
	"errors"
	"log/slog"

	"moodo/internal/api/dto"
	"moodo/internal/features/plan/service"
	"moodo/internal/pkg/errors/errs"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type PlanHandler struct {
	service  service.PlanService
	logger   *slog.Logger
	validate *validator.Validate
}

func NewPlanHandler(service service.PlanService, logger *slog.Logger) *PlanHandler {
	return &PlanHandler{
		service:  service,
		logger:   logger,
		validate: validator.New(),
	}
}

func (h *PlanHandler) sendError(c *fiber.Ctx, httpErr *errs.HTTPError) error {
	return c.Status(httpErr.Status).JSON(dto.Response[dto.Empty]{
		Status:       "error",
		Message:      httpErr.Message,
		Successfully: false,
		Error:        httpErr,
	})
}

func (h *PlanHandler) handleServiceError(c *fiber.Ctx, err error, logMsg string) error {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		return h.sendError(c, httpErr)
	}
	h.logger.Error(logMsg, "error", err)
	return h.sendError(c, errs.NewInternalServerError().WithMessage(err.Error()))
}
