package repository

import (
	"context"
	"fmt"

	"moodo/gen/sqlc"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *paymentRepository) CreateSubscription(ctx context.Context, arg sqlc.CreateSubscriptionParams) (*sqlc.CreateSubscriptionRow, error) {
	sub, err := r.queries.CreateSubscription(ctx, arg)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *paymentRepository) GetPlanByID(ctx context.Context, id int32) (*sqlc.Plan, error) {
	plan, err := r.queries.GetPlanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *paymentRepository) UpdateWorkspaceCurrentSubscription(ctx context.Context, workspaceID uuid.UUID, subscriptionID int32) error {
	var pgSubID pgtype.Int8
	pgSubID.Int64 = int64(subscriptionID)
	pgSubID.Valid = true
	_, err := r.queries.UpdateWorkspaceCurrentSubscription(ctx, sqlc.UpdateWorkspaceCurrentSubscriptionParams{
		ID:                    pgtype.UUID{Bytes: workspaceID, Valid: true},
		CurrentSubscriptionID: pgSubID,
	})
	return err
}

func (r *paymentRepository) GetSubscriptionByID(ctx context.Context, id int32) (*sqlc.GetSubscriptionByIDRow, error) {
	sub, err := r.queries.GetSubscriptionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *paymentRepository) GetSubscriptionByUserID(ctx context.Context, userID uuid.UUID) ([]sqlc.GetSubscriptionByUserIDRow, error) {
	return r.queries.GetSubscriptionByUserID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
}

func (r *paymentRepository) GetActiveSubscriptionByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*sqlc.GetActiveSubscriptionByWorkspaceIDRow, error) {
	sub, err := r.queries.GetActiveSubscriptionByWorkspaceID(ctx, pgtype.UUID{Bytes: workspaceID, Valid: true})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *paymentRepository) GetSubscriptionWithPlan(ctx context.Context, id int32) (*sqlc.GetSubscriptionWithPlanRow, error) {
	row, err := r.queries.GetSubscriptionWithPlan(ctx, id)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *paymentRepository) UpdateSubscriptionStatus(ctx context.Context, id int32, status string) (*sqlc.UpdateSubscriptionStatusRow, error) {
	sub, err := r.queries.UpdateSubscriptionStatus(ctx, sqlc.UpdateSubscriptionStatusParams{
		ID:     id,
		Status: status,
	})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *paymentRepository) UpdateWorkspaceMaxUsers(ctx context.Context, workspaceID uuid.UUID, maxUsers int32) error {
	var pgMaxUsers pgtype.Int4
	pgMaxUsers.Int32 = maxUsers
	pgMaxUsers.Valid = true
	return r.queries.UpdateWorkspaceMaxUsers(ctx, sqlc.UpdateWorkspaceMaxUsersParams{
		ID:       pgtype.UUID{Bytes: workspaceID, Valid: true},
		MaxUsers: pgMaxUsers,
	})
}

func (r *paymentRepository) UpdateSubscriptionAmountPaid(ctx context.Context, id int32, amountPaid int32) (*sqlc.UpdateSubscriptionAmountPaidRow, error) {
	sub, err := r.queries.UpdateSubscriptionAmountPaid(ctx, sqlc.UpdateSubscriptionAmountPaidParams{
		ID:         id,
		AmountPaid: amountPaid,
	})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *paymentRepository) WithTx(ctx context.Context, fn func(repo PaymentRepository) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txRepo := &paymentRepository{
		queries: r.queries.WithTx(tx),
		pool:    r.pool,
	}

	if err := fn(txRepo); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
