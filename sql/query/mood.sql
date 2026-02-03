

-- name: GetMoodWithXandY :one
SELECT * from mood where $1::int = any(range_x) and $2::int = any(range_y);

-- name: GetAllMoods :many
SELECT * from mood;

-- name: GetWorkspaceMemberID :one
SELECT id FROM workspace_members 
WHERE workspace_id = $1 AND user_id = $2 AND is_active = true AND is_deleted = false AND is_accepted = true;

-- name: CreateUserMood :one
INSERT INTO user_moodo (workspace_members_id, x, y)
VALUES ($1, $2, $3)
RETURNING id, workspace_members_id, x, y, created_at, updated_at;

-- name: GetUserMoodHistory :many
SELECT um.id, um.x, um.y, um.created_at, um.updated_at,
       m.name as mood_name
FROM user_moodo um
LEFT JOIN mood m ON um.x = any(m.range_x) AND um.y = any(m.range_y)
WHERE um.workspace_members_id = $1
ORDER BY um.created_at DESC
LIMIT $2;

-- name: GetWorkspaceMoodsByDateRange :many
SELECT um.id, um.x, um.y, um.created_at,
       wm.user_id,
       u.name as user_name,
       u.email as user_email,
       m.name as mood_name
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
JOIN users u ON wm.user_id = u.id
LEFT JOIN mood m ON um.x = any(m.range_x) AND um.y = any(m.range_y)
WHERE wm.workspace_id = $1 
  AND um.created_at >= $2 
  AND um.created_at <= $3
ORDER BY um.created_at DESC;

-- name: GetWorkspaceMoodAggregates :one
SELECT 
    COUNT(*) as total_entries,
    COALESCE(AVG(um.x), 0) as avg_x,
    COALESCE(AVG(um.y), 0) as avg_y
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
WHERE wm.workspace_id = $1 
  AND um.created_at >= $2 
  AND um.created_at <= $3;

-- name: GetMemberMoodAggregates :many
SELECT 
    wm.user_id,
    u.name as user_name,
    COUNT(*) as entry_count,
    COALESCE(AVG(um.x), 0) as avg_x,
    COALESCE(AVG(um.y), 0) as avg_y
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
JOIN users u ON wm.user_id = u.id
WHERE wm.workspace_id = $1 
  AND um.created_at >= $2 
  AND um.created_at <= $3
GROUP BY wm.user_id, u.name
ORDER BY entry_count DESC;

-- name: GetRawUserMoodByWorkSpaceMember :many
SELECT * from user_moodo where workspace_members_id = $1;

-- name: GetRawAllUserMoodo :many
SELECT * from user_moodo ;
