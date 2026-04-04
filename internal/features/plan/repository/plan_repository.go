package repository

import (
	"context"

	"moodo/gen/sqlc"
	"moodo/internal/features/plan/dto"
)

func (r *planRepository) CreatePlan(ctx context.Context, req dto.CreatePlanRequest) (*sqlc.Plan, error) {
	plan, err := r.queries.CreatePlan(ctx, sqlc.CreatePlanParams{
		Name:         req.Name,
		AmountPaise:  req.AmountPaise,
		BillingCycle: req.BillingCycle,
		RzpPlanID:    toPgText(req.RzpPlanID),
		Currency:     req.Currency,
		IsActive:     req.IsActive,
	})
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *planRepository) GetPlanByID(ctx context.Context, id int32) (*sqlc.Plan, error) {
	plan, err := r.queries.GetPlanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *planRepository) GetAllPlans(ctx context.Context) ([]sqlc.Plan, error) {
	return r.queries.GetAllPlans(ctx)
}

func (r *planRepository) UpdatePlan(ctx context.Context, id int32, req dto.UpdatePlanRequest) (*sqlc.Plan, error) {
	plan, err := r.queries.UpdatePlan(ctx, sqlc.UpdatePlanParams{
		ID:           id,
		Name:         req.Name,
		AmountPaise:  req.AmountPaise,
		BillingCycle: req.BillingCycle,
		IsActive:     req.IsActive,
	})
	if err != nil {
		return nil, err
	}
	return &plan, nil
}



