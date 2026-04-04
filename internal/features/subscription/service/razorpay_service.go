package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"moodo/gen/sqlc"
	"moodo/internal/features/subscription/dto"
	"moodo/internal/pkg/errors/errs"

	"github.com/jackc/pgx/v5/pgtype"
)

func (s *paymentService) CreateRazorpayOrder(_ context.Context, req dto.CreateRazorpayOrderRequest) (map[string]interface{}, error) {
	if s.rzp == nil {
		return map[string]interface{}{"id": "order_test_dummy"}, nil
	}

	data := map[string]interface{}{
		"amount":   req.Amount,
		"currency": req.Currency,
	}
	if req.Receipt != "" {
		data["receipt"] = req.Receipt
	}
	if req.Notes != nil {
		data["notes"] = req.Notes
	}

	order, err := s.rzp.Order.Create(data, nil)
	if err != nil {
		return nil, fmt.Errorf("razorpay order creation failed: %w", err)
	}
	return order, nil
}

func (s *paymentService) VerifyPaymentSignature(ctx context.Context, req dto.VerifyPaymentRequest) (*dto.PaymentResponse, error) {
	if s.rzp != nil && s.rzp.Auth.Secret != "" {
		// HMAC SHA256 verification: signature = HMAC_SHA256(order_id + "|" + payment_id, key_secret)
		message := req.RzpOrderID + "|" + req.RzpPaymentID
		mac := hmac.New(sha256.New, []byte(s.rzp.Auth.Secret))
		mac.Write([]byte(message))
		expectedSignature := hex.EncodeToString(mac.Sum(nil))

		if expectedSignature != req.RzpSignature {
			return nil, errs.NewBadRequestError("Payment signature verification failed", false, nil, nil, nil)
		}
	}

	arg := sqlc.CapturePaymentParams{
		RzpOrderID:   toPgText(req.RzpOrderID),
		RzpPaymentID: toPgText(req.RzpPaymentID),
		RzpSignature: toPgText(req.RzpSignature),
	}
	payment, err := s.repo.CapturePayment(ctx, arg)
	if err != nil {
		return nil, err
	}
	return toPaymentResponse(payment), nil
}

func toPaymentResponse(p *sqlc.RazorpayPayment) *dto.PaymentResponse {
	var rzpPaymentID, rzpOrderID, rzpSignature *string
	if p.RzpPaymentID.Valid {
		rzpPaymentID = &p.RzpPaymentID.String
	}
	if p.RzpOrderID.Valid {
		rzpOrderID = &p.RzpOrderID.String
	}
	if p.RzpSignature.Valid {
		rzpSignature = &p.RzpSignature.String
	}
	var paidAt *time.Time
	if p.PaidAt.Valid {
		paidAt = &p.PaidAt.Time
	}
	return &dto.PaymentResponse{
		ID:             p.ID,
		SubscriptionID: p.SubscriptionID,
		Amount:         p.Amount,
		Currency:       p.Currency,
		Status:         p.Status,
		RzpPaymentID:   rzpPaymentID,
		RzpOrderID:     rzpOrderID,
		RzpSignature:   rzpSignature,
		PaidAt:         paidAt,
		CreatedAt:      p.CreatedAt.Time,
	}
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
