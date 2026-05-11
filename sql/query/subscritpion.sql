-- name: GetActiveSubscriptionByWorkspaceID :one
SELECT s.id, s.user_id, s.workspace_id, s.plan_id, s.max_users, s.amount, s.amount_paid, s.discount, s.discount_amount, s.coupon_code, s.status, s.rzp_order_id, s.start_date, s.expire_date, s.cancelled_at, s.created_at, s.updated_at
FROM subscriptions s
WHERE s.workspace_id = $1 AND s.status = 'active';

-- name: CreateSubscription :one
INSERT INTO subscriptions (user_id, workspace_id, plan_id, max_users, amount, amount_paid, discount, discount_amount, coupon_code, status, rzp_order_id, start_date, expire_date)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id, user_id, workspace_id, plan_id, max_users, amount, amount_paid, discount, discount_amount, coupon_code, status, rzp_order_id, start_date, expire_date, cancelled_at, created_at, updated_at;

-- name: UpdateSubscriptionStatus :one
UPDATE subscriptions
SET status = $2, cancelled_at = CASE WHEN $2::varchar = 'cancelled' THEN NOW() ELSE cancelled_at END, updated_at = NOW()
WHERE id = $1
RETURNING id, user_id, workspace_id, plan_id, max_users, amount, amount_paid, discount, discount_amount, coupon_code, status, rzp_order_id, start_date, expire_date, cancelled_at, created_at, updated_at;

-- name: GetSubscriptionByID :one
SELECT id, user_id, workspace_id, plan_id, max_users, amount, amount_paid, discount, discount_amount, coupon_code, status, rzp_order_id, start_date, expire_date, cancelled_at, created_at, updated_at
FROM subscriptions
WHERE id = $1;

-- name: GetSubscriptionByUserID :many
SELECT id, user_id, workspace_id, plan_id, max_users, amount, amount_paid, discount, discount_amount, coupon_code, status, rzp_order_id, start_date, expire_date, cancelled_at, created_at, updated_at
FROM subscriptions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: CreatePlan :one
INSERT INTO plans (name, amount_paise, billing_cycle, currency, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, amount_paise, billing_cycle, currency, is_active, created_at;

-- name: GetPlanByID :one
SELECT id, name, amount_paise, billing_cycle, currency, is_active, created_at
FROM plans
WHERE id = $1;

-- name: GetAllPlans :many
SELECT id, name, amount_paise, billing_cycle, currency, is_active, created_at
FROM plans
WHERE is_active = true
ORDER BY created_at DESC;

-- name: UpdatePlan :one
UPDATE plans
SET name = $2, amount_paise = $3, billing_cycle = $4, is_active = $5
WHERE id = $1
RETURNING id, name, amount_paise, billing_cycle, currency, is_active, created_at;

-- name: CreatePayment :one
INSERT INTO razorpay_payments (subscription_id, amount, currency, status, rzp_payment_id, rzp_order_id, rzp_signature)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, subscription_id, amount, currency, status, rzp_payment_id, rzp_order_id, rzp_signature, paid_at, created_at;

-- name: CapturePayment :one
UPDATE razorpay_payments
SET status = 'captured', rzp_payment_id = $2, rzp_signature = $3, paid_at = NOW()
WHERE rzp_order_id = $1
RETURNING id, subscription_id, amount, currency, status, rzp_payment_id, rzp_order_id, rzp_signature, paid_at, created_at;

-- name: UpdateSubscriptionAmountPaid :one
UPDATE subscriptions
SET amount_paid = $2, updated_at = NOW()
WHERE id = $1
RETURNING id, user_id, workspace_id, plan_id, max_users, amount, amount_paid, discount, discount_amount, coupon_code, status, rzp_order_id, start_date, expire_date, cancelled_at, created_at, updated_at;

-- name: GetSubscriptionWithPlan :one
SELECT s.id, s.user_id, s.workspace_id, s.plan_id, s.max_users, s.amount, s.amount_paid, s.discount, s.discount_amount, s.coupon_code, s.status, s.rzp_order_id, s.start_date, s.expire_date, s.cancelled_at, s.created_at, s.updated_at,
       p.name as plan_name, p.amount_paise, p.billing_cycle, p.currency
FROM subscriptions s
JOIN plans p ON s.plan_id = p.id
WHERE s.id = $1;

-- name: GetCapturedPaymentBySubscriptionID :one
SELECT id, subscription_id, amount, currency, status, rzp_payment_id, rzp_order_id, rzp_signature, paid_at, created_at
FROM razorpay_payments
WHERE subscription_id = $1 AND status = 'captured'
ORDER BY paid_at DESC
LIMIT 1;


