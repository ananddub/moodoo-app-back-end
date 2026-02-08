-- +goose Up
ALTER TABLE workspaces ADD COLUMN max_users INT DEFAULT 10;

-- +goose Down
ALTER TABLE workspaces DROP COLUMN max_users;
