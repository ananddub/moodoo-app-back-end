package repository

import (
	"context"

	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"
)

func (r *paymentRepository) CreatePayment(ctx context.Context, req dto.CreatePaymentRequest) (*sqlc.RazorpayPayment, error) {
	payment, err := r.queries.CreatePayment(ctx, sqlc.CreatePaymentParams{
		SubscriptionID: req.SubscriptionID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Status:         req.Status,
		RzpPaymentID:   toPgText(req.RzpPaymentID),
		RzpOrderID:     toPgText(req.RzpOrderID),
		RzpSignature:   toPgText(req.RzpSignature),
	})
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) CapturePayment(ctx context.Context, arg sqlc.CapturePaymentParams) (*sqlc.RazorpayPayment, error) {
	payment, err := r.queries.CapturePayment(ctx, arg)
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) GetCapturedPaymentBySubscriptionID(ctx context.Context, subscriptionID int64) (*sqlc.RazorpayPayment, error) {
	payment, err := r.queries.GetCapturedPaymentBySubscriptionID(ctx, subscriptionID)
	if err != nil {
		return nil, err
	}
	return &payment, nil
}
