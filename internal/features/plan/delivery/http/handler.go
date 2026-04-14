package plan_http

import (
	"log/slog"

	"moodo/internal/api/handler"
	"moodo/internal/features/plan/service"
)

type PlanHandler struct {
	handler.Base
	service service.PlanService
}

func NewPlanHandler(service service.PlanService, logger *slog.Logger) *PlanHandler {
	return &PlanHandler{
		Base:    handler.NewBase(logger),
		service: service,
	}
}
