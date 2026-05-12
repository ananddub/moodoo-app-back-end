-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='subscriptions' AND column_name='rzp_subscription_id') THEN
        ALTER TABLE subscriptions RENAME COLUMN rzp_subscription_id TO rzp_order_id;
    END IF;
END$$;
ALTER TABLE plans DROP COLUMN IF EXISTS rzp_plan_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE plans ADD COLUMN IF NOT EXISTS rzp_plan_id varchar(255) UNIQUE;
ALTER TABLE subscriptions RENAME COLUMN rzp_order_id TO rzp_subscription_id;
-- +goose StatementEnd
