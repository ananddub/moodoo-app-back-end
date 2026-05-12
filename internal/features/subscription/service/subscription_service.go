package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"
	"moodo/internal/features/subscription/repository"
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

	baseAmount := plan.AmountPaise * req.MaxUsers

	var billingMonths int
	if plan.BillingCycle == "yearly" {
		billingMonths = 12
	} else {
		billingMonths = 1
	}
	startDate := time.Now()
	expireDate := startDate.AddDate(0, billingMonths, 0)

	// Calculate discount via Shopify if coupon code provided
	var discountAmount int32
	var finalAmount int32 = baseAmount
	var couponCode string

	if req.CouponCode != "" && s.shopify != nil {
		calcDiscount, err := s.shopify.CalculateDiscount(ctx, req.CouponCode, baseAmount)
		if err == nil && calcDiscount.Valid {
			discountAmount = calcDiscount.DiscountAmount
			finalAmount = calcDiscount.FinalAmount
			couponCode = req.CouponCode
		}
	}

	// Free plan — skip Razorpay, activate immediately
	if baseAmount == 0 {
		arg := sqlc.CreateSubscriptionParams{
			UserID:         pgtype.UUID{Bytes: userID, Valid: true},
			WorkspaceID:    pgtype.UUID{Bytes: req.WorkspaceID, Valid: true},
			PlanID:         req.PlanID,
			MaxUsers:       req.MaxUsers,
			Amount:         0,
			AmountPaid:     0,
			Discount:       0,
			DiscountAmount: 0,
			CouponCode:     pgtype.Text{String: couponCode, Valid: couponCode != ""},
			Status:         "active",
			RzpOrderID:     pgtype.Text{Valid: false},
			StartDate:      pgtype.Timestamp{Time: startDate, Valid: true},
			ExpireDate:     pgtype.Timestamp{Time: expireDate, Valid: true},
		}
		sub, err := s.repo.CreateSubscription(ctx, arg)
		if err != nil {
			return nil, err
		}
		if err := s.repo.UpdateWorkspaceCurrentSubscription(ctx, req.WorkspaceID, sub.ID); err != nil {
			return nil, err
		}
		if err := s.repo.UpdateWorkspaceMaxUsers(ctx, req.WorkspaceID, sub.MaxUsers); err != nil {
			return nil, err
		}
		return toSubscriptionResponse(sub), nil
	}

	// Paid plan — create Razorpay order with discounted amount
	rzpOrder, err := s.CreateRazorpayOrder(ctx, dto.CreateRazorpayOrderRequest{
		Amount:   int64(finalAmount),
		Currency: plan.Currency,
	})
	if err != nil {
		return nil, err
	}
	orderID, ok := rzpOrder["id"].(string)
	if !ok {
		return nil, fmt.Errorf("failed to parse Razorpay Order ID")
	}

	arg := sqlc.CreateSubscriptionParams{
		UserID:         pgtype.UUID{Bytes: userID, Valid: true},
		WorkspaceID:    pgtype.UUID{Bytes: req.WorkspaceID, Valid: true},
		PlanID:         req.PlanID,
		MaxUsers:       req.MaxUsers,
		Amount:         baseAmount,
		AmountPaid:     0,
		Discount:       discountAmount,
		DiscountAmount: discountAmount,
		CouponCode:     pgtype.Text{String: couponCode, Valid: couponCode != ""},
		Status:         "created",
		RzpOrderID:     pgtype.Text{Valid: false},
		StartDate:      pgtype.Timestamp{Time: startDate, Valid: true},
		ExpireDate:     pgtype.Timestamp{Time: expireDate, Valid: true},
	}

	var sub *sqlc.CreateSubscriptionRow
	err = s.repo.WithTx(ctx, func(txRepo repository.PaymentRepository) error {
		var txErr error
		sub, txErr = txRepo.CreateSubscription(ctx, arg)
		if txErr != nil {
			return txErr
		}
		_, txErr = txRepo.CreatePayment(ctx, dto.CreatePaymentRequest{
			SubscriptionID: int64(sub.ID),
			Amount:         finalAmount,
			Currency:       plan.Currency,
			Status:         "created",
			RzpOrderID:     orderID,
		})
		return txErr
	})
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
		if err := s.repo.UpdateWorkspaceCurrentSubscription(ctx, uuid.UUID(sub.WorkspaceID.Bytes), sub.ID); err != nil {
			return nil, err
		}
		if err := s.repo.UpdateWorkspaceMaxUsers(ctx, uuid.UUID(sub.WorkspaceID.Bytes), sub.MaxUsers); err != nil {
			return nil, err
		}
		// Invalidate workspace cache so max_users update is reflected immediately
		if s.redis != nil {
			workspaceID := fmt.Sprintf("%x", sub.WorkspaceID.Bytes)
			s.redis.Del(ctx, "WS:DETAIL:"+workspaceID)
			s.redis.Del(ctx, "WS:LIST:*")
		}
	}

	return toSubscriptionResponse(sub), nil
}



func (s *paymentService) UpdateSubscriptionAmountPaid(ctx context.Context, id int32, amountPaid int32) error {
	_, err := s.repo.UpdateSubscriptionAmountPaid(ctx, id, amountPaid)
	return err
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

func toSubscriptionResponse(s any) *dto.SubscriptionResponse {
	// Use reflection-like approach via type assertion to common underlying types
	// Since all row types have identical fields, we can type switch on known types
	var (
		id, maxUsers, amount, amountPaid, discount, discountAmount int32
		planID                                                     int64
		status, couponCode                                         string
		userID, workspaceID                                        pgtype.UUID
		rzpOrderID                                                 pgtype.Text
		startDate, expireDate, cancelledAt, createdAt, updatedAt   pgtype.Timestamp
	)

	switch v := any(s).(type) {
	case *sqlc.CreateSubscriptionRow:
		id, userID, workspaceID, planID, maxUsers = v.ID, v.UserID, v.WorkspaceID, v.PlanID, v.MaxUsers
		amount, amountPaid, discount, discountAmount = v.Amount, v.AmountPaid, v.Discount, v.DiscountAmount
		couponCode, status, rzpOrderID = v.CouponCode.String, v.Status, v.RzpOrderID
		startDate, expireDate, cancelledAt, createdAt, updatedAt = v.StartDate, v.ExpireDate, v.CancelledAt, v.CreatedAt, v.UpdatedAt
	case *sqlc.GetSubscriptionByIDRow:
		id, userID, workspaceID, planID, maxUsers = v.ID, v.UserID, v.WorkspaceID, v.PlanID, v.MaxUsers
		amount, amountPaid, discount, discountAmount = v.Amount, v.AmountPaid, v.Discount, v.DiscountAmount
		couponCode, status, rzpOrderID = v.CouponCode.String, v.Status, v.RzpOrderID
		startDate, expireDate, cancelledAt, createdAt, updatedAt = v.StartDate, v.ExpireDate, v.CancelledAt, v.CreatedAt, v.UpdatedAt
	case *sqlc.GetSubscriptionByUserIDRow:
		id, userID, workspaceID, planID, maxUsers = v.ID, v.UserID, v.WorkspaceID, v.PlanID, v.MaxUsers
		amount, amountPaid, discount, discountAmount = v.Amount, v.AmountPaid, v.Discount, v.DiscountAmount
		couponCode, status, rzpOrderID = v.CouponCode.String, v.Status, v.RzpOrderID
		startDate, expireDate, cancelledAt, createdAt, updatedAt = v.StartDate, v.ExpireDate, v.CancelledAt, v.CreatedAt, v.UpdatedAt
	case *sqlc.GetActiveSubscriptionByWorkspaceIDRow:
		id, userID, workspaceID, planID, maxUsers = v.ID, v.UserID, v.WorkspaceID, v.PlanID, v.MaxUsers
		amount, amountPaid, discount, discountAmount = v.Amount, v.AmountPaid, v.Discount, v.DiscountAmount
		couponCode, status, rzpOrderID = v.CouponCode.String, v.Status, v.RzpOrderID
		startDate, expireDate, cancelledAt, createdAt, updatedAt = v.StartDate, v.ExpireDate, v.CancelledAt, v.CreatedAt, v.UpdatedAt
	case *sqlc.UpdateSubscriptionStatusRow:
		id, userID, workspaceID, planID, maxUsers = v.ID, v.UserID, v.WorkspaceID, v.PlanID, v.MaxUsers
		amount, amountPaid, discount, discountAmount = v.Amount, v.AmountPaid, v.Discount, v.DiscountAmount
		couponCode, status, rzpOrderID = v.CouponCode.String, v.Status, v.RzpOrderID
		startDate, expireDate, cancelledAt, createdAt, updatedAt = v.StartDate, v.ExpireDate, v.CancelledAt, v.CreatedAt, v.UpdatedAt
	case *sqlc.UpdateSubscriptionAmountPaidRow:
		id, userID, workspaceID, planID, maxUsers = v.ID, v.UserID, v.WorkspaceID, v.PlanID, v.MaxUsers
		amount, amountPaid, discount, discountAmount = v.Amount, v.AmountPaid, v.Discount, v.DiscountAmount
		couponCode, status, rzpOrderID = v.CouponCode.String, v.Status, v.RzpOrderID
		startDate, expireDate, cancelledAt, createdAt, updatedAt = v.StartDate, v.ExpireDate, v.CancelledAt, v.CreatedAt, v.UpdatedAt
	}

	var rzpOrderIDPtr *string
	if rzpOrderID.Valid {
		rzpOrderIDPtr = &rzpOrderID.String
	}
	var cancelledAtPtr *time.Time
	if cancelledAt.Valid {
		cancelledAtPtr = &cancelledAt.Time
	}
	couponCodeStr := ""
	if couponCode != "" {
		couponCodeStr = couponCode
	}

	return &dto.SubscriptionResponse{
		ID:             id,
		UserID:         uuid.UUID(userID.Bytes),
		WorkspaceID:    uuid.UUID(workspaceID.Bytes),
		PlanID:         planID,
		MaxUsers:       maxUsers,
		Amount:         amount,
		AmountPaid:     amountPaid,
		Discount:       discount,
		DiscountAmount: discountAmount,
		CouponCode:     couponCodeStr,
		Status:         status,
		RzpOrderID:     rzpOrderIDPtr,
		StartDate:      startDate.Time,
		ExpireDate:     expireDate.Time,
		CancelledAt:    cancelledAtPtr,
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
}

func toSubscriptionWithPlanResponse(row *sqlc.GetSubscriptionWithPlanRow) *dto.SubscriptionWithPlanResponse {
	var rzpOrderID *string
	if row.RzpOrderID.Valid {
		rzpOrderID = &row.RzpOrderID.String
	}
	var cancelledAt *time.Time
	if row.CancelledAt.Valid {
		cancelledAt = &row.CancelledAt.Time
	}
	var couponCode string
	if row.CouponCode.Valid {
		couponCode = row.CouponCode.String
	}
	return &dto.SubscriptionWithPlanResponse{
		SubscriptionResponse: dto.SubscriptionResponse{
			ID:             row.ID,
			UserID:         uuid.UUID(row.UserID.Bytes),
			WorkspaceID:    uuid.UUID(row.WorkspaceID.Bytes),
			PlanID:         row.PlanID,
			MaxUsers:       row.MaxUsers,
			Amount:         row.Amount,
			AmountPaid:     row.AmountPaid,
			Discount:       row.Discount,
			DiscountAmount: row.DiscountAmount,
			CouponCode:     couponCode,
			Status:         row.Status,
			RzpOrderID:     rzpOrderID,
			StartDate:      row.StartDate.Time,
			ExpireDate:     row.ExpireDate.Time,
			CancelledAt:    cancelledAt,
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
		},
		PlanName:     row.PlanName,
		AmountPaise:  row.AmountPaise,
		BillingCycle: row.BillingCycle,
		Currency:     row.Currency,
	}
}
