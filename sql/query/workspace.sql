-- name: CreateWorkspace :one
INSERT INTO workspaces (name, slug, description, logo_url, max_users)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, slug, description, logo_url, max_users, is_active, created_at, updated_at;

-- name: GetWorkspaceByID :one
SELECT id, name, slug, description, logo_url, max_users, employee_range, is_active, created_at, updated_at
FROM workspaces
WHERE id = $1 AND is_active = true;

-- name: GetWorkspaceBySlug :one
SELECT id, name, slug, description, logo_url, max_users, employee_range, is_active, created_at, updated_at
FROM workspaces
WHERE slug = $1 AND is_active = true;

-- name: UpdateWorkspace :one
UPDATE workspaces
SET name = $2, slug = $3, description = $4, logo_url = $5, max_users = $6, updated_at = NOW()
WHERE id = $1
RETURNING id, name, slug, description, logo_url, max_users, is_active, created_at, updated_at;

-- name: InviteWorkspaceMember :one
INSERT INTO workspace_members (workspace_id, user_id, is_accepted, is_active)
VALUES ($1, $2, false, true)
ON CONFLICT (workspace_id, user_id) DO UPDATE
SET is_active = true, is_deleted = false, is_accepted = false, is_rejected = false, updated_at = NOW()
RETURNING id, workspace_id, user_id, is_accepted, is_active, created_at, updated_at;

-- name: AddWorkspaceMember :one
INSERT INTO workspace_members (workspace_id, user_id, is_accepted, is_active)
VALUES ($1, $2, true, true)
ON CONFLICT (workspace_id, user_id) DO UPDATE
SET is_active = true, is_deleted = false, is_accepted = true, is_rejected = false, updated_at = NOW()
RETURNING id, workspace_id, user_id, is_accepted, is_active, created_at, updated_at;

-- name: AcceptWorkspaceInvitation :one
UPDATE workspace_members
SET is_accepted = true, is_rejected = false, updated_at = NOW()
WHERE workspace_id = $1 AND user_id = $2
RETURNING id, workspace_id, user_id, is_accepted, is_active, created_at, updated_at;

-- name: RejectWorkspaceInvitation :one
UPDATE workspace_members
SET is_accepted = false, is_rejected = true, updated_at = NOW()
WHERE workspace_id = $1 AND user_id = $2
RETURNING id, workspace_id, user_id, is_accepted, is_active, created_at, updated_at;

-- name: RemoveWorkspaceMember :exec
UPDATE workspace_members
SET is_active = false, is_deleted = true, updated_at = NOW()
WHERE workspace_id = $1 AND user_id = $2;

-- name: GetWorkspaceMembers :many
SELECT u.id, u.email, u.name, u.preferred_name, u.avatar_url, wm.is_accepted, wm.is_rejected, wm.created_at as joined_at
FROM workspace_members wm
JOIN users u ON wm.user_id = u.id
WHERE wm.workspace_id = $1 AND wm.is_active = true AND wm.is_deleted = false AND wm.is_rejected = false;

-- name: GetWorkspacesByUserID :many
SELECT w.id, w.name, w.slug, w.logo_url, wm.is_accepted
FROM workspaces w
JOIN workspace_members wm ON w.id = wm.workspace_id
WHERE wm.user_id = $1 AND w.is_active = true AND wm.is_active = true AND wm.is_deleted = false AND wm.is_accepted = true;

-- name: CheckSlugExists :one
SELECT EXISTS(SELECT 1 FROM workspaces WHERE slug = $1);

-- name: GetWorkspaceStats :one
SELECT 
    COUNT(*) FILTER (WHERE is_active = true AND is_deleted = false AND is_rejected = false) as total_members,
    COUNT(*) FILTER (WHERE is_accepted = true AND is_active = true AND is_deleted = false) as accepted_members,
    COUNT(*) FILTER (WHERE is_accepted = false AND is_rejected = false AND is_active = true AND is_deleted = false) as pending_members,
    COUNT(*) FILTER (WHERE is_rejected = true) as rejected_members
FROM workspace_members
WHERE workspace_id = $1;

-- name: GetPendingInvitations :many
SELECT w.id, w.name, w.slug, w.logo_url, wm.created_at as invited_at
FROM workspaces w
JOIN workspace_members wm ON w.id = wm.workspace_id
WHERE wm.user_id = $1 AND wm.is_accepted = false AND wm.is_rejected = false AND wm.is_active = true AND wm.is_deleted = false;

-- name: UpdateWorkspaceCurrentSubscription :one
UPDATE workspaces
SET current_subscription_id = $2, updated_at = NOW()
WHERE id = $1
RETURNING id, name, slug, description, logo_url, max_users, is_active, current_subscription_id, created_at, updated_at;

-- name: UpdateWorkspaceDetails :one
UPDATE workspaces
SET
    name = CASE WHEN $2::text != '' THEN $2::text ELSE name END,
    employee_range = CASE WHEN $3::text != '' THEN $3::text ELSE employee_range END,
    updated_at = NOW()
WHERE id = $1
RETURNING id, name, slug, employee_range, is_active, created_at, updated_at;

-- name: UpdateWorkspaceMaxUsers :exec
UPDATE workspaces
SET max_users = $2, updated_at = NOW()
WHERE id = $1;

-- name: CountActiveSeats :one
SELECT
    COUNT(*) FILTER (
        WHERE wm.is_active = true AND wm.is_deleted = false AND wm.is_rejected = false
    ) as occupied_seats,
    (SELECT COALESCE(w.max_users, 10) FROM workspaces w WHERE w.id = $1) as max_seats
FROM workspace_members wm
WHERE wm.workspace_id = $1;
