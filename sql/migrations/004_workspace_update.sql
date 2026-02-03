-- +goose UP
ALTER TABLE workspaces ADD COLUMN max_users INT DEFAULT 10;

-- +goose DOWN
ALTER TABLE workspaces DROP COLUMN max_users;
