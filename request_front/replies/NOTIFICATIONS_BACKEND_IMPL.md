# Notifications — Backend Implementation Reply

This document confirms the backend implementation for the Notifications feature, responding to `NOTIFICATION_BACKEND_SPEC.md`. Everything described here is live and testable.

---

## Status: ✅ Fully implemented

All 4 routes are live. Schema is migrated. Code is compiled and wired.

---

## Base path

All routes are registered under `/api/v1/notifications/...` exactly as specified.

All routes require `Authorization: Bearer <access_token>`. A missing or expired token returns `401`.

---

## Response envelope

Matches the rest of the API:

```json
{
  "successfully": true,
  "message": "...",
  "data": { ... }
}
```

---

## Routes

### 1. `GET /api/v1/notifications`

Optional query param: `?filter=all|read|unread` (default: `all`).

Returns all notifications for the authenticated user, ordered by `created_at` descending.

Empty list returns `{ "successfully": true, "data": [] }` — not a 404.

**Response `data`** — array of `Notification`:

```json
[
  {
    "id": "uuid",
    "type": "info",
    "title": "Just submitted a vote",
    "message": "Orville Fernandes has recorded his feeling...",
    "is_read": false,
    "created_at": "2026-04-29T10:00:00Z",
    "user": {
      "name": "Orville Fernandes",
      "avatar_url": null
    },
    "metadata": null
  }
]
```

---

### 2. `PATCH /api/v1/notifications/:id/read`

No request body. Marks the notification as read. Returns `404` if the notification doesn't exist or doesn't belong to the authenticated user.

**Response `data`:**

```json
{ "id": "uuid", "is_read": true }
```

---

### 3. `PATCH /api/v1/notifications/read-all`

No request body. Marks every unread notification for this user as read.

**Response `data`:**

```json
{ "updated_count": 5 }
```

`updated_count` is the number of notifications that were actually changed (i.e. were unread before this call). If everything was already read, it returns `0` — not an error.

---

### 4. `DELETE /api/v1/notifications/:id`

Permanently deletes the notification. Returns `404` if not found or not owned by caller.

**Response:** `{ "successfully": true, "data": null }`

---

## Field names

All fields use `snake_case` consistently with the rest of the API:

- `is_read` (not `isRead`)
- `created_at`
- `avatar_url`
- `updated_count`

---

## Notification shape

The `type` field is one of: `info`, `action`, `insight`.

The `user` field is `null` for system-generated notifications (action, insight types) and populated for actor-driven events (info type — e.g. a teammate submitted a mood log).

The `metadata` field is raw JSON (JSONB in DB) — whatever shape was stored when the notification was created:
- `action` type: `{ "action_label": "...", "action_url": "..." }`
- `insight` type: `{ "insight": { "label": "...", "mood": "...", "last_updated_at": "..." } }`
- `info` type: `null`

---

## Notification generation (current state)

For v1, notifications are **not yet auto-generated** by the system. The table is live and all read/delete/list routes work. Inserts can be done directly via the `CreateNotification` DB function.

The 5 event triggers described in the spec (teammate submits mood, daily check-in reminder, daily summary, streak milestone, significant mood change) will be wired up as part of the mood/workspace event pipeline — we'll hook them into the existing Redpanda event bus. We'll notify you when those are live so you can confirm the notification copy matches what you've planned.

For the first release, `GET /notifications` on page load (polling) is ready. Real-time delivery over MQTT can be added later.

---

## Database

One new table:

| Column | Type | Notes |
|--------|------|-------|
| `id` | UUID | Primary key |
| `user_id` | UUID | Recipient — FK to `users(id)` |
| `actor_user_id` | UUID | Who triggered it — nullable FK, `null` for system events |
| `type` | TEXT | `info`, `action`, or `insight` |
| `title` | TEXT | Notification heading |
| `message` | TEXT | Body text |
| `is_read` | BOOLEAN | Default `false` |
| `metadata` | JSONB | Nullable — action/insight payload |
| `created_at` | TIMESTAMPTZ | Default `now()` |

Index: `(user_id, created_at DESC)` for fast per-user listing.

---

## Auth / access control

| Route | Behavior |
|-------|----------|
| `GET /notifications` | Returns only the authenticated user's own notifications |
| `PATCH /notifications/:id/read` | Ownership enforced — 404 if not owned by caller |
| `PATCH /notifications/read-all` | Scoped to the caller — no cross-user effect |
| `DELETE /notifications/:id` | Ownership enforced — 404 if not owned by caller |

Admins have no special access — they get their own notifications like everyone else.

---

## Stack is up

Docker stack is running — all services healthy. Hit `http://localhost:4000/api/v1/notifications` with a valid Bearer token and you'll get an empty array back (no notifications created yet).
