-- name: ListSupportTickets :many
SELECT
    st.id, st.display_id, st.subject, st.status, st.priority,
    u.name AS creator_name,
    st.last_activity_at, st.created_at
FROM support_tickets st
JOIN users u ON u.id = st.user_id
WHERE st.user_id = $1
ORDER BY st.last_activity_at DESC;

-- name: GetSupportTicketByID :one
SELECT
    st.id, st.display_id, st.subject, st.status, st.priority,
    st.user_id,
    u.name AS creator_name,
    u.avatar_url AS creator_avatar_url,
    st.last_activity_at, st.created_at
FROM support_tickets st
JOIN users u ON u.id = st.user_id
WHERE st.id = $1;

-- name: CreateSupportTicket :one
INSERT INTO support_tickets (user_id, subject, priority)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateTicketLastActivity :exec
UPDATE support_tickets SET last_activity_at = now() WHERE id = $1;

-- name: UpdateTicketStatus :exec
UPDATE support_tickets SET status = $2 WHERE id = $1;

-- name: GetSupportMessagesByTicketID :many
SELECT
    stm.id, stm.ticket_id, stm.author_id, stm.is_support_team, stm.body, stm.created_at,
    u.name AS author_name,
    u.avatar_url AS author_avatar_url
FROM support_ticket_messages stm
JOIN users u ON u.id = stm.author_id
WHERE stm.ticket_id = $1
ORDER BY stm.created_at ASC;

-- name: CreateSupportTicketMessage :one
INSERT INTO support_ticket_messages (ticket_id, author_id, is_support_team, body)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSupportAttachmentsByTicketID :many
SELECT
    sa.id, sa.message_id, sa.uploader_id, sa.filename, sa.url, sa.size_bytes, sa.content_type, sa.created_at
FROM support_attachments sa
JOIN support_ticket_messages stm ON stm.id = sa.message_id
WHERE stm.ticket_id = $1
ORDER BY sa.created_at ASC;

-- name: CreateSupportAttachment :one
INSERT INTO support_attachments (uploader_id, filename, url, size_bytes, content_type)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: LinkAttachmentToMessage :one
UPDATE support_attachments
SET message_id = $1
WHERE id = $2 AND uploader_id = $3 AND message_id IS NULL
RETURNING *;

-- name: GetSupportAttachmentByID :one
SELECT * FROM support_attachments WHERE id = $1;
