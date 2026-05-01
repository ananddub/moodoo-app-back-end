# Notifications — Backend Spec

This document describes what the frontend expects from the backend for the Notifications feature. The frontend already has a notifications page and service layer — currently running on mock data. We need the real endpoints before going live.

**Status:** We've checked the current backend OpenAPI docs (`backend_docs/openapi3.json`) and confirmed there are **no notification routes implemented yet**. Please implement per this spec and reply with your implementation details when done — we'll swap the mock service for real API calls at that point.

---

## Base path

All routes live under `/api/v1/notifications/...`

Every route requires `Authorization: Bearer <access_token>`. A missing or expired token returns `401`.

---

## Response envelope

Same envelope as the rest of the API:

```json
{
  "successfully": true,
  "message": "optional string",
  "data": { ... }
}
```

---

## Routes

### 1. List notifications

```
GET /api/v1/notifications
Authorization: Bearer <token>
```

Optional query param: `?filter=all|read|unread` (default: `all`)

Returns all notifications for the authenticated user, ordered by `created_at` descending (newest first).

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
  },
  {
    "id": "uuid",
    "type": "action",
    "title": "Take a quick check-in",
    "message": "How are you feeling right now?",
    "is_read": false,
    "created_at": "2026-04-29T09:00:00Z",
    "user": null,
    "metadata": {
      "action_label": "Tap to Record Mood",
      "action_url": "/dashboard"
    }
  },
  {
    "id": "uuid",
    "type": "insight",
    "title": "Your mood pattern today",
    "message": "Here's a quick snapshot of how your day...",
    "is_read": true,
    "created_at": "2026-04-29T08:00:00Z",
    "user": null,
    "metadata": {
      "insight": {
        "label": "Your Mood Today is",
        "mood": "High and Pleasant",
        "last_updated_at": "2026-04-29T07:00:00Z"
      }
    }
  }
]
```

**Empty list:** return `{ "successfully": true, "data": [] }` — not a 404.

---

### 2. Mark single notification as read

```
PATCH /api/v1/notifications/:id/read
Authorization: Bearer <token>
```

No request body.

Marks the notification as read. Returns `404` if the notification doesn't exist or doesn't belong to the authenticated user.

**Response `data`:**

```json
{ "id": "uuid", "is_read": true }
```

---

### 3. Mark all as read

```
PATCH /api/v1/notifications/read-all
Authorization: Bearer <token>
```

No request body. Marks every notification for this user as read.

**Response `data`:**

```json
{ "updated_count": 5 }
```

---

### 4. Delete notification

```
DELETE /api/v1/notifications/:id
Authorization: Bearer <token>
```

Permanently deletes the notification. Returns `404` if not found or not owned by caller.

**Response:** `{ "successfully": true, "data": null }`

---

## Notification types

The frontend renders three types differently. The `type` field must be one of these exact strings:

| Type | When triggered | Extra `metadata` |
|---|---|---|
| `info` | General system events — streak updates, mood change alerts, team activity (someone submitted a vote) | none (or `user` field with name) |
| `action` | System requests the user to do something — check-in reminders, pending invites | `action_label` (button text), `action_url` (where to navigate on click) |
| `insight` | AI/summary digest — "Your mood pattern today" type cards | `insight.label`, `insight.mood`, `insight.last_updated_at` |

---

## When are notifications generated?

Based on our UI we expect the backend to generate these events:

| Event | Type | Who gets it |
|---|---|---|
| A teammate submits a mood log | `info` | Workspace admins / team leads |
| Daily check-in reminder (scheduled) | `action` | All users who haven't logged today |
| Daily mood summary / pattern | `insight` | The user whose moods were summarized |
| Streak milestone (3 days, 7 days, etc.) | `info` | The user |
| Significant mood change detected | `info` | The user |

If you're generating these from a different set of triggers, let us know and we'll adjust the UI copy.

---

## Notification shape (TypeScript — frontend reference)

```typescript
export type NotificationType = "info" | "action" | "insight";

export interface Notification {
  id: string;
  type: NotificationType;
  title: string;
  message: string;
  is_read: boolean;       // snake_case to match backend convention
  created_at: string;     // ISO 8601
  user?: {
    name: string;
    avatar_url?: string | null;
  } | null;
  metadata?: {
    // action type
    action_label?: string;
    action_url?: string;
    // insight type
    insight?: {
      label: string;
      mood: string;
      last_updated_at: string;
    };
  } | null;
}
```

> **Note:** Our current frontend type uses `isRead` (camelCase) from the mock. Once you confirm the field name, we'll update to match — either `is_read` or `isRead`, your call, just keep it consistent with the rest of the API.

---

## Real-time delivery (nice to have)

We know the backend uses MQTT for pub/sub in other places. If you're pushing notifications over MQTT, let us know:
- The topic pattern (e.g. `user/{user_id}/notifications`)
- The message shape
- Whether the REST endpoint is the source of truth (we poll) or just a history store (MQTT is primary)

For the first release, polling via `GET /notifications` on page load is fine. We can add a real-time layer later.

---

## Auth / access control

| Route | Who can call it |
|---|---|
| `GET /notifications` | Any authenticated user — returns only their own |
| `PATCH /notifications/:id/read` | The notification's owner |
| `PATCH /notifications/read-all` | Any authenticated user |
| `DELETE /notifications/:id` | The notification's owner |

Admins have no special access here — they get their own notifications like everyone else.

---

## Database schema (suggested)

```sql
CREATE TABLE notifications (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type         TEXT NOT NULL,               -- info | action | insight
    title        TEXT NOT NULL,
    message      TEXT NOT NULL,
    is_read      BOOLEAN NOT NULL DEFAULT false,
    metadata     JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notifications_user_created ON notifications(user_id, created_at DESC);
```

---

## Error codes the frontend handles

| HTTP | Meaning | Frontend behaviour |
|---|---|---|
| `400` | Validation failure | Console error, no crash |
| `401` | Token expired | Axios interceptor retries after refresh |
| `404` | Notification not found | Silently ignore (optimistic update already applied) |
| `5xx` | Server error | Console error, no crash |
