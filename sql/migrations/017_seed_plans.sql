-- +goose Up
-- +goose StatementBegin

INSERT INTO plans (name, amount_paise, billing_cycle, currency, is_active) VALUES
    ('Free',         0,      'monthly', 'INR', true),
    ('Free Yearly',  0,      'yearly',  'INR', true),
    ('Pro Monthly',  49900,  'monthly', 'INR', true),
    ('Pro Yearly',   499900, 'yearly',  'INR', true)
ON CONFLICT DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM plans WHERE name IN ('Free', 'Free Yearly', 'Pro Monthly', 'Pro Yearly');

-- +goose StatementEnd
