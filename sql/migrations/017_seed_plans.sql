-- +goose Up
-- +goose StatementBegin

INSERT INTO plans (name, amount_paise, billing_cycle, currency, is_active) VALUES
    ('Free',         0,      'monthly', 'INR', true),
    ('Free Yearly',  0,      'yearly',  'INR', true),
    ('Pro Monthly',  100,  'monthly', 'INR', true),
    ('Pro Yearly',   1000, 'yearly',  'INR', true)
ON CONFLICT DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM subscriptions WHERE plan_id IN (SELECT id FROM plans WHERE name IN ('Free', 'Free Yearly', 'Pro Monthly', 'Pro Yearly'));
DELETE FROM plans WHERE name IN ('Free', 'Free Yearly', 'Pro Monthly', 'Pro Yearly');

-- +goose StatementEnd
