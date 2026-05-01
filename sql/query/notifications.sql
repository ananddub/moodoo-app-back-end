-- name: ListNotifications :many
SELECT
    n.id, n.user_id, n.actor_user_id, n.type, n.title, n.message, n.is_read, n.metadata, n.created_at,
    u.name AS actor_name,
    u.avatar_url AS actor_avatar_url
FROM notifications n
LEFT JOIN users u ON u.id = n.actor_user_id
WHERE n.user_id = $1
  AND (
    $2::text = 'all'
    OR ($2::text = 'read' AND n.is_read = true)
    OR ($2::text = 'unread' AND n.is_read = false)
  )
ORDER BY n.created_at DESC;

-- name: GetNotificationByID :one
SELECT
    n.id, n.user_id, n.actor_user_id, n.type, n.title, n.message, n.is_read, n.metadata, n.created_at,
    u.name AS actor_name,
    u.avatar_url AS actor_avatar_url
FROM notifications n
LEFT JOIN users u ON u.id = n.actor_user_id
WHERE n.id = $1;

-- name: MarkNotificationRead :one
UPDATE notifications
SET is_read = true
WHERE id = $1 AND user_id = $2
RETURNING id, is_read;

-- name: MarkAllNotificationsRead :one
WITH updated AS (
    UPDATE notifications
    SET is_read = true
    WHERE user_id = $1 AND is_read = false
    RETURNING id
)
SELECT COUNT(*)::int AS updated_count FROM updated;

-- name: DeleteNotification :exec
DELETE FROM notifications WHERE id = $1 AND user_id = $2;

-- name: CreateNotification :one
INSERT INTO notifications (user_id, actor_user_id, type, title, message, metadata)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: BroadcastNotification :execrows
INSERT INTO notifications (user_id, actor_user_id, type, title, message)
SELECT wm.user_id, $1, 'info', $2, $3
FROM workspace_members wm
WHERE wm.workspace_id = $4
  AND wm.is_accepted = true
  AND wm.is_active = true
  AND wm.is_deleted = false;
