package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *paymentService) CreateSubscription(ctx context.Context, req dto.CreateSubscriptionRequest, userID uuid.UUID) (*dto.SubscriptionResponse, error) {
	plan, err := s.repo.GetPlanByID(ctx, int32(req.PlanID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Plan not found", false, nil)
		}
		return nil, err
	}

	amount := plan.AmountPaise * req.MaxUsers

	rzpOrder, err := s.CreateRazorpayOrder(ctx, dto.CreateRazorpayOrderRequest{
		Amount:   int64(amount),
		Currency: plan.Currency,
	})
	if err != nil {
		return nil, err
	}
	orderID, ok := rzpOrder["id"].(string)
	if !ok {
		return nil, fmt.Errorf("failed to parse Razorpay Order ID")
	}

	var billingMonths int
	if plan.BillingCycle == "yearly" {
		billingMonths = 12
	} else {
		billingMonths = 1
	}
	startDate := time.Now()
	expireDate := startDate.AddDate(0, billingMonths, 0)

	arg := sqlc.CreateSubscriptionParams{
		UserID:            pgtype.UUID{Bytes: userID, Valid: true},
		WorkspaceID:       pgtype.UUID{Bytes: req.WorkspaceID, Valid: true},
		PlanID:            req.PlanID,
		MaxUsers:          req.MaxUsers,
		Amount:            amount,
		AmountPaid:        0,
		Discount:          0,
		Status:            "created",
		RzpSubscriptionID: pgtype.Text{Valid: false},
		StartDate:         pgtype.Timestamp{Time: startDate, Valid: true},
		ExpireDate:        pgtype.Timestamp{Time: expireDate, Valid: true},
	}
	sub, err := s.repo.CreateSubscription(ctx, arg)
	if err != nil {
		return nil, err
	}

	_, err = s.repo.CreatePayment(ctx, dto.CreatePaymentRequest{
		SubscriptionID: int64(sub.ID),
		Amount:         amount,
		Currency:       plan.Currency,
		Status:         "created",
		RzpOrderID:     orderID,
	})
	if err != nil {
		return nil, err
	}

	err = s.repo.UpdateWorkspaceCurrentSubscription(ctx, req.WorkspaceID, sub.ID)
	if err != nil {
		return nil, err
	}

	resp := toSubscriptionResponse(sub)
	resp.RzpOrderID = &orderID
	return resp, nil
}

func (s *paymentService) GetSubscriptionByID(ctx context.Context, id int32) (*dto.SubscriptionResponse, error) {
	sub, err := s.repo.GetSubscriptionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Subscription not found", false, nil)
		}
		return nil, err
	}
	return toSubscriptionResponse(sub), nil
}

func (s *paymentService) GetMySubscriptions(ctx context.Context, userID uuid.UUID) ([]dto.SubscriptionResponse, error) {
	subs, err := s.repo.GetSubscriptionByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	responses := make([]dto.SubscriptionResponse, len(subs))
	for i, sub := range subs {
		responses[i] = *toSubscriptionResponse(&sub)
	}
	return responses, nil
}

func (s *paymentService) GetActiveSubscriptionByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*dto.SubscriptionResponse, error) {
	sub, err := s.repo.GetActiveSubscriptionByWorkspaceID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("No active subscription found for this workspace", false, nil)
		}
		return nil, err
	}
	return toSubscriptionResponse(sub), nil
}

func (s *paymentService) GetSubscriptionWithPlan(ctx context.Context, id int32) (*dto.SubscriptionWithPlanResponse, error) {
	row, err := s.repo.GetSubscriptionWithPlan(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Subscription not found", false, nil)
		}
		return nil, err
	}
	return toSubscriptionWithPlanResponse(row), nil
}

func (s *paymentService) UpdateSubscriptionStatus(ctx context.Context, id int32, status string) (*dto.SubscriptionResponse, error) {
	_, err := s.repo.GetSubscriptionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Subscription not found", false, nil)
		}
		return nil, err
	}

	sub, err := s.repo.UpdateSubscriptionStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}

	if status == "active" {
		_ = s.repo.UpdateWorkspaceMaxUsers(ctx, uuid.UUID(sub.WorkspaceID.Bytes), sub.MaxUsers)
	}

	return toSubscriptionResponse(sub), nil
}



func (s *paymentService) CancelSubscription(ctx context.Context, id int32, userID uuid.UUID) (*dto.SubscriptionResponse, error) {
	existing, err := s.repo.GetSubscriptionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("Subscription not found", false, nil)
		}
		return nil, err
	}

	if uuid.UUID(existing.UserID.Bytes) != userID {
		return nil, errs.NewForbiddenError("Only the subscription owner can cancel", false)
	}

	if existing.Status == "cancelled" {
		return nil, errs.NewBadRequestError("Subscription is already cancelled", false, nil, nil, nil)
	}

	sub, err := s.repo.UpdateSubscriptionStatus(ctx, id, "cancelled")
	if err != nil {
		return nil, err
	}
	return toSubscriptionResponse(sub), nil
}

func toSubscriptionResponse(s *sqlc.Subscription) *dto.SubscriptionResponse {
	var rzpSubID *string
	if s.RzpSubscriptionID.Valid {
		rzpSubID = &s.RzpSubscriptionID.String
	}
	var cancelledAt *time.Time
	if s.CancelledAt.Valid {
		cancelledAt = &s.CancelledAt.Time
	}
	return &dto.SubscriptionResponse{
		ID:                s.ID,
		UserID:            uuid.UUID(s.UserID.Bytes),
		WorkspaceID:       uuid.UUID(s.WorkspaceID.Bytes),
		PlanID:            s.PlanID,
		MaxUsers:          s.MaxUsers,
		Amount:            s.Amount,
		AmountPaid:        s.AmountPaid,
		Discount:          s.Discount,
		Status:            s.Status,
		RzpSubscriptionID: rzpSubID,
		StartDate:         s.StartDate.Time,
		ExpireDate:        s.ExpireDate.Time,
		CancelledAt:       cancelledAt,
		CreatedAt:         s.CreatedAt.Time,
		UpdatedAt:         s.UpdatedAt.Time,
	}
}

func toSubscriptionWithPlanResponse(row *sqlc.GetSubscriptionWithPlanRow) *dto.SubscriptionWithPlanResponse {
	var rzpSubID *string
	if row.RzpSubscriptionID.Valid {
		rzpSubID = &row.RzpSubscriptionID.String
	}
	var cancelledAt *time.Time
	if row.CancelledAt.Valid {
		cancelledAt = &row.CancelledAt.Time
	}
	return &dto.SubscriptionWithPlanResponse{
		SubscriptionResponse: dto.SubscriptionResponse{
			ID:                row.ID,
			UserID:            uuid.UUID(row.UserID.Bytes),
			WorkspaceID:       uuid.UUID(row.WorkspaceID.Bytes),
			PlanID:            row.PlanID,
			MaxUsers:          row.MaxUsers,
			Amount:            row.Amount,
			AmountPaid:        row.AmountPaid,
			Discount:          row.Discount,
			Status:            row.Status,
			RzpSubscriptionID: rzpSubID,
			StartDate:         row.StartDate.Time,
			ExpireDate:        row.ExpireDate.Time,
			CancelledAt:       cancelledAt,
			CreatedAt:         row.CreatedAt.Time,
			UpdatedAt:         row.UpdatedAt.Time,
		},
		PlanName:     row.PlanName,
		AmountPaise:  row.AmountPaise,
		BillingCycle: row.BillingCycle,
		Currency:     row.Currency,
	}
}
