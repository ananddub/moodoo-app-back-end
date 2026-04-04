package repository

import (
	"context"

	"moodo/gen/sqlc"
	"moodo/internal/features/plan/dto"

	"github.com/jackc/pgx/v5/pgtype"
)

type PlanRepository interface {
	CreatePlan(ctx context.Context, req dto.CreatePlanRequest) (*sqlc.Plan, error)
	GetPlanByID(ctx context.Context, id int32) (*sqlc.Plan, error)
	GetAllPlans(ctx context.Context) ([]sqlc.Plan, error)
	UpdatePlan(ctx context.Context, id int32, req dto.UpdatePlanRequest) (*sqlc.Plan, error)
}

type planRepository struct {
	queries *sqlc.Queries
}

func NewPlanRepository(queries *sqlc.Queries) PlanRepository {
	return &planRepository{queries: queries}
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
