

-- name: GetMoodWithXandY :one
SELECT * from mood where $1::int = any(range_x) and $2::int = any(range_y);

-- name: GetAllMoods :many
SELECT * from mood;

-- name: GetWorkspaceMemberID :one
SELECT id FROM workspace_members 
WHERE workspace_id = $1 AND user_id = $2 AND is_active = true AND is_deleted = false AND is_accepted = true;

-- name: CreateUserMood :one
INSERT INTO user_moodo (workspace_members_id, x, y, tags)
VALUES ($1, $2, $3, $4)
RETURNING id, workspace_members_id, x, y, tags, created_at, updated_at;

-- name: GetUserMoodHistory :many
SELECT um.id, um.x, um.y, um.tags, um.created_at, um.updated_at,
       m.name as mood_name
FROM user_moodo um
LEFT JOIN mood m ON um.x = any(m.range_x) AND um.y = any(m.range_y)
WHERE um.workspace_members_id = $1
ORDER BY um.created_at DESC
LIMIT $2;

-- name: GetWorkspaceMoodDistribution :many
SELECT m.name as mood_name,
       COUNT(*) as entry_count
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
LEFT JOIN mood m ON um.x = any(m.range_x) AND um.y = any(m.range_y)
WHERE wm.workspace_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3
  AND m.name IS NOT NULL
GROUP BY m.name;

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

-- name: GetTopMoodTags :many
SELECT unnest(um.tags) AS tag, COUNT(*) AS count
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
WHERE wm.workspace_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3
  AND array_length(um.tags, 1) > 0
GROUP BY tag
ORDER BY count DESC
LIMIT 5;

-- name: GetWorkspaceDailyMoodBreakdown :many
SELECT
    DATE(um.created_at) AS day_date,
    AVG(um.x)::float8   AS avg_x,
    AVG(um.y)::float8   AS avg_y,
    COUNT(*)            AS entry_count
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
WHERE wm.workspace_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3
GROUP BY DATE(um.created_at)
ORDER BY day_date;

-- name: GetMemberDailyMoodBreakdown :many
SELECT
    DATE(um.created_at) AS day_date,
    AVG(um.x)::float8   AS avg_x,
    AVG(um.y)::float8   AS avg_y,
    COUNT(*)            AS entry_count
FROM user_moodo um
WHERE um.workspace_members_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3
GROUP BY DATE(um.created_at)
ORDER BY day_date;

-- name: GetRawUserMoodByWorkSpaceMember :many
SELECT * from user_moodo where workspace_members_id = $1;

-- name: GetRawAllUserMoodo :many
SELECT * from user_moodo ;

-- name: GetMemberMoodAggregates :one
SELECT
    COUNT(*) as total_entries,
    COALESCE(AVG(um.x), 0) as avg_x,
    COALESCE(AVG(um.y), 0) as avg_y
FROM user_moodo um
WHERE um.workspace_members_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3;

-- name: GetMemberMoodDistribution :many
SELECT m.name as mood_name,
       COUNT(*) as entry_count
FROM user_moodo um
LEFT JOIN mood m ON um.x = any(m.range_x) AND um.y = any(m.range_y)
WHERE um.workspace_members_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3
  AND m.name IS NOT NULL
GROUP BY m.name;

-- name: GetMemberTopMoodTags :many
SELECT unnest(um.tags) AS tag, COUNT(*) AS count
FROM user_moodo um
WHERE um.workspace_members_id = $1
  AND um.created_at >= $2
  AND um.created_at <= $3
  AND array_length(um.tags, 1) > 0
GROUP BY tag
ORDER BY count DESC
LIMIT 5;

-- name: CountUserCheckins :one
SELECT COUNT(*)
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
WHERE wm.user_id = $1
  AND ($2::uuid IS NULL OR wm.workspace_id = $2);
