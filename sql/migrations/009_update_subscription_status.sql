-- +goose Up
-- +goose StatementBegin
ALTER TABLE subscriptions DROP CONSTRAINT subscriptions_status_check;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_status_check CHECK (status in ('created','pending','active','halted','cancelled','completed'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- WARNING: This down migration could fail if there are rows with 'created' or 'pending' status.
ALTER TABLE subscriptions DROP CONSTRAINT subscriptions_status_check;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_status_check CHECK (status in ('active','halted','cancelled','completed'));
-- +goose StatementEnd
