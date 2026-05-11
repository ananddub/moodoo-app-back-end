-- +goose Up
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS employee_range VARCHAR(20);

-- +goose Down
ALTER TABLE workspaces DROP COLUMN IF EXISTS employee_range;
