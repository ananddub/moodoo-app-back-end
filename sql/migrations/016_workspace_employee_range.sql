-- +goose Up
ALTER TABLE workspaces ADD COLUMN employee_range VARCHAR(20);

-- +goose Down
ALTER TABLE workspaces DROP COLUMN employee_range;
