-- name: GetLatestUserMoodInWorkspace :one
SELECT um.x, um.y, m.name AS mood_name
FROM user_moodo um
JOIN workspace_members wm ON um.workspace_members_id = wm.id
LEFT JOIN mood m ON um.x = ANY(m.range_x) AND um.y = ANY(m.range_y)
WHERE wm.workspace_id = $1 AND wm.user_id = $2
ORDER BY um.created_at DESC
LIMIT 1;

-- name: CreateReflection :one
INSERT INTO user_reflections (user_id, workspace_id, body, mood_name, mood_x, mood_y)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListUserReflections :many
SELECT * FROM user_reflections
WHERE user_id = $1
  AND workspace_id = $2
  AND ($3::text = '' OR body ILIKE '%' || $3 || '%')
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: CountUserReflections :one
SELECT COUNT(*) FROM user_reflections
WHERE user_id = $1
  AND workspace_id = $2
  AND ($3::text = '' OR body ILIKE '%' || $3 || '%');

-- name: DeleteReflection :one
DELETE FROM user_reflections WHERE id = $1 AND user_id = $2 RETURNING id;
