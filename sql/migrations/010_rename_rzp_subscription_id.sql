-- +goose Up
-- +goose StatementBegin
ALTER TABLE subscriptions RENAME COLUMN rzp_subscription_id TO rzp_order_id;
ALTER TABLE plans DROP COLUMN IF EXISTS rzp_plan_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE plans ADD COLUMN IF NOT EXISTS rzp_plan_id varchar(255) UNIQUE;
ALTER TABLE subscriptions RENAME COLUMN rzp_order_id TO rzp_subscription_id;
-- +goose StatementEnd
