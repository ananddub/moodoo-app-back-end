package service

import (
	"context"
	"errors"

	"moodo/internal/features/subscription/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *paymentService) GetCapturedPayment(ctx context.Context, subscriptionID int32, userID uuid.UUID) (*dto.PaymentResponse, error) {
	sub, err := s.repo.GetSubscriptionByID(ctx, subscriptionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("subscription not found", false, nil)
		}
		return nil, err
	}

	subUserID, err := uuid.FromBytes(sub.UserID.Bytes[:])
	if err != nil || !sub.UserID.Valid || subUserID != userID {
		return nil, errs.NewForbiddenError("you do not have access to this subscription", false)
	}

	payment, err := s.repo.GetCapturedPaymentBySubscriptionID(ctx, int64(subscriptionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("no invoice available for this subscription", false, nil)
		}
		return nil, err
	}

	return toPaymentResponse(payment), nil
}

func (s *paymentService) GetInvoiceReceipt(ctx context.Context, subscriptionID int32) (*dto.InvoiceReceiptResponse, error) {
	subWithPlan, err := s.repo.GetSubscriptionWithPlan(ctx, subscriptionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("subscription not found", false, nil)
		}
		return nil, err
	}

	payment, err := s.repo.GetCapturedPaymentBySubscriptionID(ctx, int64(subscriptionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("no invoice available for this subscription", false, nil)
		}
		return nil, err
	}

	paidAt := payment.CreatedAt.Time
	if payment.PaidAt.Valid {
		paidAt = payment.PaidAt.Time
	}

	rzpPaymentID := ""
	if payment.RzpPaymentID.Valid {
		rzpPaymentID = payment.RzpPaymentID.String
	}

	return &dto.InvoiceReceiptResponse{
		SubscriptionID: int32(payment.SubscriptionID),
		PlanName:       subWithPlan.PlanName,
		AmountPaise:    payment.Amount,
		Currency:       payment.Currency,
		Status:         payment.Status,
		PaidAt:         paidAt,
		RzpPaymentID:   rzpPaymentID,
	}, nil
}
