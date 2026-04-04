package service

import (
	"context"

	"moodo/internal/features/plan/dto"
	"moodo/internal/features/plan/repository"
)

type PlanService interface {
	CreatePlan(ctx context.Context, req dto.CreatePlanRequest) (*dto.PlanResponse, error)
	GetPlanByID(ctx context.Context, id int32) (*dto.PlanResponse, error)
	GetAllPlans(ctx context.Context) ([]dto.PlanResponse, error)
	UpdatePlan(ctx context.Context, id int32, req dto.UpdatePlanRequest) (*dto.PlanResponse, error)
}

type planService struct {
	repo repository.PlanRepository
}

func NewPlanService(repo repository.PlanRepository) PlanService {
	return &planService{repo: repo}
}
