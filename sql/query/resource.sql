
-- name: GetResourceById :one
SELECT * FROM resources WHERE id = $1;

-- name: GetResourceByWorkspaceId :many
SELECT * FROM resources WHERE workspace_id = $1 AND url IS NOT NULL AND url != '';

-- name: CreateResource :one
INSERT INTO resources (workspace_id, name, description, url, type, created_by) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: UpdateResource :one
UPDATE resources SET name = $2, description = $3, url = $4, type = $5, updated_at = NOW() WHERE id = $1 RETURNING *;

-- name: DeleteResource :one
DELETE FROM resources WHERE id = $1 RETURNING *;

-- name: GetResourceByWorkspaceIdAndType :many
SELECT * FROM resources WHERE workspace_id = $1 AND type = $2;

-- name: GetResourceByWorkspaceIdAndName :one
SELECT * FROM resources WHERE workspace_id = $1 AND name = $2;

-- name: GetResourceByWorkspaceIdAndUrl :one
SELECT * FROM resources WHERE workspace_id = $1 AND url = $2;
