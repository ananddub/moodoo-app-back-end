# Broadcast Notification — Frontend Spec

Feature: Admin can send a notification to all members in their workspace.

---

## What we need

### `POST /api/v1/workspaces/:workspace_id/notifications/broadcast`

**Auth:** Admin only. Return `403` if caller is not the workspace admin.

**Request body:**

```json
{ "message": "Don't forget to check in today — it takes 10 seconds." }
```

- `message` — required, 1–500 chars. Plain text, no HTML.

**Response 200:**

```json
{ "successfully": true, "data": null }
```

**Response 403:**

```json
{ "successfully": false, "message": "only admins can broadcast" }
```

---

## How it lands on member devices

Each workspace member should receive a notification of type `"info"` in the existing notifications feed (`GET /notifications`). Something like:

```json
{
  "id": "uuid",
  "type": "info",
  "title": "Message from your admin",
  "message": "<the broadcast text verbatim>",
  "is_read": false,
  "created_at": "..."
}
```

No new notification type needed — `"info"` is fine.

---

## Frontend behaviour

- Admin opens Notifications page → "Create" tab → types message → taps "Send Notification"
- Button is disabled while message is empty (already handled in UI)
- On success: clear the textarea, show a brief "Sent!" confirmation
- On failure: show an inline error below the textarea

---

## What we are NOT asking for

- Scheduling / send-at-time — not needed now
- Per-member targeting — broadcast to whole workspace only
- Push (APNs/FCM) — in-app feed is enough for now
