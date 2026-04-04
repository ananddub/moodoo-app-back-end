package dto

import "time"

type CreatePaymentRequest struct {
	SubscriptionID int64  `json:"subscription_id" validate:"required"`
	Amount         int32  `json:"amount" validate:"required,gt=0"`
	Currency       string `json:"currency" validate:"required"`
	Status         string `json:"status" validate:"required,oneof=created authorized captured failed refunded"`
	RzpPaymentID   string `json:"rzp_payment_id"`
	RzpOrderID     string `json:"rzp_order_id"`
	RzpSignature   string `json:"rzp_signature"`
}

type PaymentResponse struct {
	ID             int32      `json:"id"`
	SubscriptionID int64      `json:"subscription_id"`
	Amount         int32      `json:"amount"`
	Currency       string     `json:"currency"`
	Status         string     `json:"status"`
	RzpPaymentID   *string    `json:"rzp_payment_id,omitempty"`
	RzpOrderID     *string    `json:"rzp_order_id,omitempty"`
	RzpSignature   *string    `json:"rzp_signature,omitempty"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type CreateRazorpayOrderRequest struct {
	Amount   int64                  `json:"amount" validate:"required,gt=0"`
	Currency string                 `json:"currency" validate:"required"`
	Receipt  string                 `json:"receipt"`
	Notes    map[string]interface{} `json:"notes"`
}

type VerifyPaymentRequest struct {
	SubscriptionID int64  `json:"subscription_id" validate:"required"`
	RzpOrderID     string `json:"rzp_order_id" validate:"required"`
	RzpPaymentID   string `json:"rzp_payment_id" validate:"required"`
	RzpSignature   string `json:"rzp_signature" validate:"required"`
}
