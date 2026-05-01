package service

import (
	"context"
	"errors"
	"time"

	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *paymentService) GetCapturedPayment(ctx context.Context, subscriptionID int32, userID uuid.UUID) (*dto.PaymentResponse, error) {
	subWithPlan, err := s.repo.GetSubscriptionWithPlan(ctx, subscriptionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError("subscription not found", false, nil)
		}
		return nil, err
	}

	subUserID, err := uuid.FromBytes(subWithPlan.UserID.Bytes[:])
	if err != nil || !subWithPlan.UserID.Valid || subUserID != userID {
		return nil, errs.NewForbiddenError("you do not have access to this subscription", false)
	}

	payment, err := s.repo.GetCapturedPaymentBySubscriptionID(ctx, int64(subscriptionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Free plans never produce a Razorpay payment — synthesize a $0 receipt
			// so the user can still download an invoice for their records.
			if subWithPlan.AmountPaise == 0 {
				return freePaymentResponse(subWithPlan), nil
			}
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
			if subWithPlan.AmountPaise == 0 {
				return freeInvoiceReceipt(subWithPlan), nil
			}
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

func freePaidAt(sub *sqlc.GetSubscriptionWithPlanRow) time.Time {
	if sub.StartDate.Valid {
		return sub.StartDate.Time
	}
	if sub.CreatedAt.Valid {
		return sub.CreatedAt.Time
	}
	return time.Now()
}

func freePaymentResponse(sub *sqlc.GetSubscriptionWithPlanRow) *dto.PaymentResponse {
	paidAt := freePaidAt(sub)
	return &dto.PaymentResponse{
		ID:             0,
		SubscriptionID: int64(sub.ID),
		Amount:         0,
		Currency:       sub.Currency,
		Status:         "free",
		PaidAt:         &paidAt,
		CreatedAt:      paidAt,
	}
}

func freeInvoiceReceipt(sub *sqlc.GetSubscriptionWithPlanRow) *dto.InvoiceReceiptResponse {
	return &dto.InvoiceReceiptResponse{
		SubscriptionID: sub.ID,
		PlanName:       sub.PlanName,
		AmountPaise:    0,
		Currency:       sub.Currency,
		Status:         "free",
		PaidAt:         freePaidAt(sub),
		RzpPaymentID:   "",
	}
}
