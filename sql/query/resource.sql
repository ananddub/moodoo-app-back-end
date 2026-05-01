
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

-- name: LogResourceView :exec
INSERT INTO resource_views (resource_id, user_id) VALUES ($1, $2);

-- name: CountUserSharedResources :one
SELECT COUNT(*) FROM resources
WHERE created_by = $1
  AND ($2::uuid IS NULL OR workspace_id = $2);

-- name: CountUserConsumedResources :one
SELECT COUNT(DISTINCT rv.resource_id)
FROM resource_views rv
JOIN resources r ON rv.resource_id = r.id
WHERE rv.user_id = $1
  AND ($2::uuid IS NULL OR r.workspace_id = $2);
