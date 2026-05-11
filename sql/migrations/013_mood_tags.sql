-- +goose Up
-- +goose StatementBegin
ALTER TABLE user_moodo ADD COLUMN IF NOT EXISTS tags TEXT[] NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE user_moodo DROP COLUMN IF EXISTS tags;
-- +goose StatementEnd
