# Support Tickets — Backend Implementation Reply

This document confirms the backend implementation for the Help & Support feature, responding to `SUPPORT_BACKEND_SPEC.md`. Everything described here is live and testable.

---

## Status: ✅ Fully implemented

All 5 routes are live. Schema is migrated. Code is compiled and wired.

---

## Base path

All routes are registered under `/api/v1/support/...` exactly as specified.

All routes require `Authorization: Bearer <access_token>`. A missing or expired token returns `401`.

---

## Response envelope

The response shape is identical to the rest of the API and matches what was specified:

```json
{
  "successfully": true,
  "message": "...",
  "data": { ... }
}
```

Error shape:
```json
{
  "successfully": false,
  "message": "Cannot reply to a closed ticket",
  "error": { "code": "BAD_REQUEST", "message": "...", "status": 400 }
}
```

> Note: `error.code` is a string constant (e.g. `"BAD_REQUEST"`, `"NOT_FOUND"`) matching the rest of the API. The `status` field inside `error` carries the numeric HTTP code. This is consistent with every other endpoint in this backend.

---

## Routes

### 1. `GET /api/v1/support/tickets`

Returns all tickets created by the authenticated user, ordered by `last_activity_at` descending.

**Response `data`** — array of `TicketListItem` (empty array `[]` if no tickets, never 404):

```json
[
  {
    "id": "uuid",
    "display_id": "Stk-1001",
    "subject": "Failed Login Spike",
    "status": "open",
    "priority": "high",
    "creator_name": "Amit Sharma",
    "last_activity_at": "2026-01-10T10:00:00Z",
    "created_at": "2026-01-10T10:00:00Z"
  }
]
```

---

### 2. `GET /api/v1/support/tickets/:id`

Returns the full ticket with all messages (oldest first) and their attachments.

Only the ticket creator can call this — any other authenticated user gets `403`.

**Response `data`** — `TicketResponse`:

```json
{
  "id": "uuid",
  "display_id": "Stk-1001",
  "subject": "Failed Login Spike",
  "status": "open",
  "priority": "high",
  "creator_name": "Amit Sharma",
  "creator_avatar_url": "https://minio.../avatars/amit.jpg",
  "last_activity_at": "2026-01-14T10:00:00Z",
  "created_at": "2026-01-10T10:00:00Z",
  "messages": [
    {
      "id": "uuid",
      "ticket_id": "uuid",
      "author_name": "Amit Sharma",
      "author_avatar_url": "https://...",
      "is_support_team": false,
      "body": "Hello Support Team,\n\nI'm unable to log into my account...",
      "attachments": [],
      "created_at": "2026-01-10T10:00:00Z"
    }
  ]
}
```

`creator_avatar_url` is `null` if the user has no avatar set. `messages` is always an array, never null. Each message's `attachments` is always an array, never null.

---

### 3. `POST /api/v1/support/tickets`

Creates a new ticket and the first message in one call.

**Request body:**
```json
{
  "subject": "Failed Login Spike",
  "body": "Hello Support Team,\n\nI'm unable to log in...",
  "priority": "high"
}
```

- `subject` — required
- `body` — required. Stored as the first message, `is_support_team: false`
- `priority` — optional, defaults to `"low"`. Accepted values: `low`, `medium`, `high`

Returns `400` if `subject` or `body` is missing.

**Response `data`** — full `TicketResponse` (same shape as GET detail above).

Status code on success: `201 Created`.

---

### 4. `POST /api/v1/support/tickets/:id/reply`

Adds a message to an existing ticket.

**Request body:**
```json
{
  "body": "Thank you, I've reset my password and it's working now.",
  "attachment_ids": ["uuid1", "uuid2"]
}
```

- `body` — required
- `attachment_ids` — optional, can be omitted or `[]`. Each ID must be a UUID returned from the upload endpoint, uploaded by this user, and not yet linked to another message. Any invalid ID returns `400`.

**Authorization:**
- Ticket creator → `is_support_team: false` on the new message
- Admin user (`is_admin: true`) → `is_support_team: true` on the new message
- Anyone else → `403`

**Side effects on success:**
- `last_activity_at` on the ticket bumped to now
- If the replying user is admin AND ticket status was `open` → status auto-transitions to `in_progress`

**Error cases:**
| HTTP | Condition |
|---|---|
| `404` | Ticket ID does not exist |
| `403` | Caller is neither creator nor admin |
| `400` | Ticket is `closed` |
| `400` | An `attachment_id` is invalid, already linked, or not owned by caller |

**Response `data`** — full updated `TicketResponse` including the newly added message. Frontend can replace local state directly with this.

---

### 5. `POST /api/v1/support/attachments`

Uploads a file before submitting a reply. Returns the attachment record with its ID.

**Request:** `multipart/form-data`, field name `file`.

**Response `data`:**
```json
{
  "id": "uuid",
  "filename": "screenshot.jpeg",
  "url": "https://minio.../moodo-avatars/support-attachments/uuid-screenshot.jpeg",
  "size_bytes": 614400,
  "content_type": "image/jpeg",
  "created_at": "2026-01-10T10:00:00Z"
}
```

Collect the returned `id` values and pass them in `attachment_ids` when calling the reply endpoint.

**Limits:**
- Max file size: **10 MB**. Larger files return `413 Request Entity Too Large`.
- If `Content-Type` header is missing on the file part, backend defaults to `application/octet-stream`.

**Storage note:** Files are stored in MinIO under the key prefix `support-attachments/{uuid}-{filename}` in the existing bucket. The `url` in the response is a direct public URL — the frontend can render it in an `<img>` tag immediately, no extra fetch needed.

Status code on success: `201 Created`.

---

## Status transitions

Implemented exactly as specified:

```
open ──(admin replies)──► in_progress ──(manual close, backend only)──► closed
 │                                                                            ▲
 └──────────────────────────────────────────────────────────────────────────┘
```

- `open → in_progress`: automatic on first admin reply
- `→ closed`: no frontend UI yet — will be a future admin endpoint
- Once `closed`, no replies accepted (`400`)
- No backwards transitions

---

## Database

Three new tables, one sequence:

| Table | Purpose |
|---|---|
| `support_tickets` | One row per ticket |
| `support_ticket_messages` | One row per message (including the first one created on ticket creation) |
| `support_attachments` | One row per uploaded file; `message_id` is NULL until linked via reply |
| `support_ticket_seq` | Drives `display_id` — starts at 1001, global counter |

`display_id` is generated automatically on insert via `DEFAULT ('Stk-' || nextval('support_ticket_seq'))`. It never changes after creation.

---

## What's not yet implemented

| Item | Notes |
|---|---|
| Close ticket endpoint | Spec notes frontend has no UI for this yet. Can be added as `PATCH /support/tickets/:id/status` (admin only) when needed. |
| Orphaned attachment cleanup | Spec marks this optional. Attachments uploaded but never linked to a reply just sit in storage. A cleanup job can be added later. |
| Dedicated support role | Currently `is_admin: true` = support agent. A separate role can be added when needed without changing the response contract. |
