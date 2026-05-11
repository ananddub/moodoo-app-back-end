-- +goose Up
-- +goose StatementBegin

ALTER TABLE subscriptions
    ADD COLUMN IF NOT EXISTS coupon_code varchar(255),
    ADD COLUMN IF NOT EXISTS discount_amount integer not null default 0;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE subscriptions
    DROP COLUMN IF EXISTS coupon_code,
    DROP COLUMN IF EXISTS discount_amount;

-- +goose StatementEnd
