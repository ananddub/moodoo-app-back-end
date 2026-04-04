package dto

import "time"

type CreatePlanRequest struct {
	Name         string `json:"name" validate:"required"`
	AmountPaise  int32  `json:"amount_paise" validate:"required,gt=0"`
	BillingCycle string `json:"billing_cycle" validate:"required,oneof=monthly yearly"`
	RzpPlanID    string `json:"rzp_plan_id"`
	Currency     string `json:"currency" validate:"required"`
	IsActive     bool   `json:"is_active"`
}

type UpdatePlanRequest struct {
	Name         string `json:"name" validate:"required"`
	AmountPaise  int32  `json:"amount_paise" validate:"required,gt=0"`
	BillingCycle string `json:"billing_cycle" validate:"required,oneof=monthly yearly"`
	IsActive     bool   `json:"is_active"`
}

type PlanResponse struct {
	ID           int32     `json:"id"`
	Name         string    `json:"name"`
	AmountPaise  int32     `json:"amount_paise"`
	BillingCycle string    `json:"billing_cycle"`
	RzpPlanID    *string   `json:"rzp_plan_id,omitempty"`
	Currency     string    `json:"currency"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}
