package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateSubscriptionRequest struct {
	WorkspaceID uuid.UUID `json:"workspace_id" validate:"required"`
	PlanID      int64     `json:"plan_id" validate:"required"`
	MaxUsers    int32     `json:"max_users" validate:"required,gt=0"`
	CouponCode  string    `json:"coupon_code,omitempty"`
}


type SubscriptionResponse struct {
	ID             int32      `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	WorkspaceID    uuid.UUID  `json:"workspace_id"`
	PlanID         int64      `json:"plan_id"`
	MaxUsers       int32      `json:"max_users"`
	Amount         int32      `json:"amount"`
	AmountPaid     int32      `json:"amount_paid"`
	Discount       int32      `json:"discount"`
	DiscountAmount int32      `json:"discount_amount"`
	CouponCode     string     `json:"coupon_code,omitempty"`
	Status         string     `json:"status"`
	RzpOrderID     *string    `json:"rzp_order_id,omitempty"`
	StartDate      time.Time  `json:"start_date"`
	ExpireDate     time.Time  `json:"expire_date"`
	CancelledAt    *time.Time `json:"cancelled_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type SubscriptionWithPlanResponse struct {
	SubscriptionResponse
	PlanName     string `json:"plan_name"`
	AmountPaise  int32  `json:"amount_paise"`
	BillingCycle string `json:"billing_cycle"`
	Currency     string `json:"currency"`
}

type SubscriptionStatusResponse struct {
	Status     string `json:"status"`
	IsVerified bool   `json:"is_verified"`
}

type InvoiceResponse struct {
	URL       string `json:"url"`
	Filename  string `json:"filename,omitempty"`
	ExpiresIn int    `json:"expires_in,omitempty"`
}

type InvoiceReceiptResponse struct {
	SubscriptionID int32     `json:"subscription_id"`
	PlanName       string    `json:"plan_name"`
	AmountPaise    int32     `json:"amount_paise"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	PaidAt         time.Time `json:"paid_at"`
	RzpPaymentID   string    `json:"rzp_payment_id,omitempty"`
}
