package repository

import (
	"context"
	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository interface {
	// Plans
	GetPlanByID(ctx context.Context, id int32) (*sqlc.Plan, error)

	// Subscriptions
	CreateSubscription(ctx context.Context, arg sqlc.CreateSubscriptionParams) (*sqlc.CreateSubscriptionRow, error)
	GetSubscriptionByID(ctx context.Context, id int32) (*sqlc.GetSubscriptionByIDRow, error)
	GetSubscriptionByUserID(ctx context.Context, userID uuid.UUID) ([]sqlc.GetSubscriptionByUserIDRow, error)

	GetActiveSubscriptionByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*sqlc.GetActiveSubscriptionByWorkspaceIDRow, error)
	GetSubscriptionWithPlan(ctx context.Context, id int32) (*sqlc.GetSubscriptionWithPlanRow, error)
	UpdateSubscriptionStatus(ctx context.Context, id int32, status string) (*sqlc.UpdateSubscriptionStatusRow, error)
	UpdateSubscriptionAmountPaid(ctx context.Context, id int32, amountPaid int32) (*sqlc.UpdateSubscriptionAmountPaidRow, error)

	// Payments
	CreatePayment(ctx context.Context, req dto.CreatePaymentRequest) (*sqlc.RazorpayPayment, error)
	CapturePayment(ctx context.Context, arg sqlc.CapturePaymentParams) (*sqlc.RazorpayPayment, error)
	GetCapturedPaymentBySubscriptionID(ctx context.Context, subscriptionID int64) (*sqlc.RazorpayPayment, error)

	// Workspace mapping
	UpdateWorkspaceCurrentSubscription(ctx context.Context, workspaceID uuid.UUID, subscriptionID int32) error
	UpdateWorkspaceMaxUsers(ctx context.Context, workspaceID uuid.UUID, maxUsers int32) error

	// Transaction support
	WithTx(ctx context.Context, fn func(repo PaymentRepository) error) error
}

type paymentRepository struct {
	queries *sqlc.Queries
	pool    *pgxpool.Pool
}

func NewPaymentRepository(queries *sqlc.Queries, pool *pgxpool.Pool) PaymentRepository {
	return &paymentRepository{queries: queries, pool: pool}
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
