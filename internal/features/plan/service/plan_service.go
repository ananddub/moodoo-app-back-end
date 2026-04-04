package service

import (
	"context"
	"errors"

	"moodo/gen/sqlc"
	"moodo/internal/features/plan/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/jackc/pgx/v5"
)

func (s *planService) CreatePlan(ctx context.Context, req dto.CreatePlanRequest) (*dto.PlanResponse, error) {
	plan, err := s.repo.CreatePlan(ctx, req)
	if err != nil {
		return nil, err
	}
	return toPlanResponse(plan), nil
}

func (s *planService) GetPlanByID(ctx context.Context, id int32) (*dto.PlanResponse, error) {
	plan, err := s.repo.GetPlanByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Plan not found", false, nil)
		}
		return nil, err
	}
	return toPlanResponse(plan), nil
}

func (s *planService) GetAllPlans(ctx context.Context) ([]dto.PlanResponse, error) {
	plans, err := s.repo.GetAllPlans(ctx)
	if err != nil {
		return nil, err
	}
	responses := make([]dto.PlanResponse, len(plans))
	for i, p := range plans {
		responses[i] = *toPlanResponse(&p)
	}
	return responses, nil
}

func (s *planService) UpdatePlan(ctx context.Context, id int32, req dto.UpdatePlanRequest) (*dto.PlanResponse, error) {
	_, err := s.repo.GetPlanByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Plan not found", false, nil)
		}
		return nil, err
	}

	plan, err := s.repo.UpdatePlan(ctx, id, req)
	if err != nil {
		return nil, err
	}
	return toPlanResponse(plan), nil
}

func toPlanResponse(p *sqlc.Plan) *dto.PlanResponse {
	var rzpPlanID *string
	if p.RzpPlanID.Valid {
		rzpPlanID = &p.RzpPlanID.String
	}
	return &dto.PlanResponse{
		ID:           p.ID,
		Name:         p.Name,
		AmountPaise:  p.AmountPaise,
		BillingCycle: p.BillingCycle,
		RzpPlanID:    rzpPlanID,
		Currency:     p.Currency,
		IsActive:     p.IsActive,
		CreatedAt:    p.CreatedAt.Time,
	}
}
