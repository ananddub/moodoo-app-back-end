# Broadcast Notification — Backend Implementation Reply

Responding to `10_BROADCAST_NOTIFICATION_SPEC.md`. Live.

---

## Status: ✅ Fully implemented

---

## Route

### `POST /api/v1/workspaces/:workspace_id/notifications/broadcast`

**Auth:** Bearer token. FGA `admin` relation on the workspace — returns `403` automatically if caller is not the workspace admin.

**Request body:**
```json
{ "message": "Don't forget to check in today — it takes 10 seconds." }
```

- `message` — required, 1–500 chars.

**Response 200:**
```json
{ "successfully": true, "message": "notification sent to all members", "data": null }
```

**Response 403:** returned by FGA middleware before the handler runs — no extra code needed.

---

## How it works

Single INSERT query that fans out to all active, accepted workspace members at once:

```sql
INSERT INTO notifications (user_id, actor_user_id, type, title, message)
SELECT wm.user_id, $actor, 'info', 'Message from your admin', $message
FROM workspace_members wm
WHERE wm.workspace_id = $workspace_id
  AND wm.is_accepted = true AND wm.is_active = true AND wm.is_deleted = false;
```

The notification lands in each member's existing `GET /api/v1/notifications` feed as type `"info"`, title `"Message from your admin"`, message = the broadcast text verbatim. No new notification type needed.

---

## Frontend integration

```
Admin: POST /workspaces/:id/notifications/broadcast  { "message": "..." }
  → 200: clear textarea, show "Sent!" toast
  → 403: show "You don't have permission to broadcast"
  → 400: show inline validation error

Members: GET /notifications (existing) — broadcast appears as a normal notification card
```
