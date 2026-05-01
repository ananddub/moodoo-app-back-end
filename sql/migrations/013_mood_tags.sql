-- +goose Up
-- +goose StatementBegin
ALTER TABLE user_moodo ADD COLUMN tags TEXT[] NOT NULL DEFAULT '{}';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE user_moodo DROP COLUMN tags;
-- +goose StatementEnd
