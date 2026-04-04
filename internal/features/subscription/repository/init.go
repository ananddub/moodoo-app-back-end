package repository

import (
	"context"

	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type PaymentRepository interface {
	// Plans
	GetPlanByID(ctx context.Context, id int32) (*sqlc.Plan, error)

	// Subscriptions
	CreateSubscription(ctx context.Context, arg sqlc.CreateSubscriptionParams) (*sqlc.Subscription, error)
	GetSubscriptionByID(ctx context.Context, id int32) (*sqlc.Subscription, error)
	GetSubscriptionByUserID(ctx context.Context, userID uuid.UUID) ([]sqlc.Subscription, error)

	GetActiveSubscriptionByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*sqlc.Subscription, error)
	GetSubscriptionWithPlan(ctx context.Context, id int32) (*sqlc.GetSubscriptionWithPlanRow, error)
	UpdateSubscriptionStatus(ctx context.Context, id int32, status string) (*sqlc.Subscription, error)

	// Payments
	CreatePayment(ctx context.Context, req dto.CreatePaymentRequest) (*sqlc.RazorpayPayment, error)
	CapturePayment(ctx context.Context, arg sqlc.CapturePaymentParams) (*sqlc.RazorpayPayment, error)

	// Workspace mapping
	UpdateWorkspaceCurrentSubscription(ctx context.Context, workspaceID uuid.UUID, subscriptionID int32) error
	UpdateWorkspaceMaxUsers(ctx context.Context, workspaceID uuid.UUID, maxUsers int32) error
}

type paymentRepository struct {
	queries *sqlc.Queries
}

func NewPaymentRepository(queries *sqlc.Queries) PaymentRepository {
	return &paymentRepository{queries: queries}
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
