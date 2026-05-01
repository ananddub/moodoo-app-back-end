# Support Tickets — Backend Spec

This document describes exactly what the frontend expects from the backend for the Help & Support feature. Every field name, type, and behaviour here is already wired into the frontend — changing them requires a matching frontend update.

---

## Base path

All routes live under `/api/v1/support/...`

Every route requires `Authorization: Bearer <access_token>`. A missing or expired token should return `401`.

---

## Response envelope

Every response — success or error — must use this shape. The frontend checks `successfully` before reading `data`.

```json
{
  "successfully": true,
  "message": "optional human string",
  "data": { ... }
}
```

Error shape:
```json
{
  "successfully": false,
  "message": "Something went wrong",
  "error": { "code": 400, "message": "subject is required" }
}
```

---

## Routes

### 1. List tickets

```
GET /api/v1/support/tickets
Authorization: Bearer <token>
```

Returns all tickets the authenticated user created, ordered by `last_activity_at` descending (most recent activity first).

**Response `data`** — array of `TicketListItem`:

```json
[
  {
    "id": "uuid",
    "display_id": "Stk-1023",
    "subject": "Failed Login Spike",
    "status": "open",
    "priority": "high",
    "creator_name": "Amit Sharma",
    "last_activity_at": "2026-01-10T10:00:00Z",
    "created_at": "2026-01-10T10:00:00Z"
  }
]
```

**Field notes:**
- `id` — internal UUID used for API calls (e.g. `GET /tickets/:id`)
- `display_id` — human-readable, format `Stk-XXXX`, auto-generated sequentially. Shown in the table and detail view. Never changes after creation.
- `status` — one of `open`, `in_progress`, `closed`
- `priority` — one of `low`, `medium`, `high`
- `last_activity_at` — updated every time a message is added to the ticket. The list sorts by this.
- No `messages` array here — list view only needs metadata.

**Empty list:** return `{ "successfully": true, "data": [] }` — not a 404.

---

### 2. Get ticket detail

```
GET /api/v1/support/tickets/:id
Authorization: Bearer <token>
```

Returns the full ticket including all messages in chronological order (oldest first). Only the creator of the ticket can fetch it — return `403` if another user tries.

**Response `data`** — `TicketResponse`:

```json
{
  "id": "uuid",
  "display_id": "Stk-1023",
  "subject": "Failed Login Spike",
  "status": "open",
  "priority": "high",
  "creator_name": "Amit Sharma",
  "creator_avatar_url": "https://minio.example.com/avatars/amit.jpg",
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
    },
    {
      "id": "uuid",
      "ticket_id": "uuid",
      "author_name": "Uday Goel",
      "author_avatar_url": null,
      "is_support_team": true,
      "body": "Hello Amit,\n\nThank you for reaching out...",
      "attachments": [],
      "created_at": "2026-01-11T12:00:00Z"
    }
  ]
}
```

**Field notes:**
- `creator_avatar_url` — optional, can be `null`. Frontend renders initials fallback.
- `messages` — always an array, never null. Empty array if somehow a ticket exists with no messages (shouldn't happen in practice since creation adds the first message).
- `is_support_team: true` — the frontend renders the moodoo branding footer on that message card. Set this to `true` for any reply made by an admin/support agent, `false` for the user's own messages.
- `attachments` on each message — array, can be empty `[]`. See attachment shape below.

**Attachment shape** (inside a message):

```json
{
  "id": "uuid",
  "filename": "Screenshot 10-01-2026 0002 www.moodoo.com.jpeg",
  "url": "https://minio.example.com/support-attachments/uuid.jpeg",
  "size_bytes": 614400,
  "content_type": "image/jpeg",
  "created_at": "2026-01-10T10:00:00Z"
}
```

- `url` must be a publicly accessible URL (or a long-lived presigned URL). The frontend renders it directly in an `<img>` tag inside the preview modal — no extra fetch.
- `content_type` is used by the frontend to decide whether to show an image preview or a "Preview not available" fallback.

---

### 3. Create ticket

```
POST /api/v1/support/tickets
Authorization: Bearer <token>
Content-Type: application/json
```

**Request body:**

```json
{
  "subject": "Failed Login Spike",
  "body": "Hello Support Team,\n\nI'm unable to log in...",
  "priority": "high"
}
```

**Field notes:**
- `subject` — required, non-empty string
- `body` — required, non-empty string. Becomes the first message on the ticket, with `is_support_team: false`.
- `priority` — optional, defaults to `"low"` if omitted. Values: `low`, `medium`, `high`.

**On success:**

- Creates a ticket record with `status: "open"`.
- Creates the first `TicketMessage` record from `body`, attributed to the authenticated user, `is_support_team: false`.
- Sets `last_activity_at` = now, `created_at` = now.
- Generates `display_id` as `Stk-<padded sequential number>` (e.g. `Stk-1001`, `Stk-1002`...). The counter can be global across all tickets.

**Response `data`** — full `TicketResponse` (same shape as GET detail above).

**Errors:**
- `400` if `subject` or `body` is missing/empty.

---

### 4. Reply to ticket

```
POST /api/v1/support/tickets/:id/reply
Authorization: Bearer <token>
Content-Type: application/json
```

**Request body:**

```json
{
  "body": "Thank you, I've reset my password and it's working now.",
  "attachment_ids": ["uuid1", "uuid2"]
}
```

**Field notes:**
- `body` — required, non-empty string
- `attachment_ids` — optional array of pre-uploaded attachment UUIDs (from the upload endpoint below). Can be omitted or empty `[]`.

**Authorization:**
- The ticket creator can reply (to add follow-ups).
- Support team agents can also reply — the backend sets `is_support_team: true` on their messages based on the user's role.
- Return `403` if the authenticated user is neither the ticket creator nor a support agent.
- Return `404` if the ticket doesn't exist.
- Return `400` if the ticket is `closed` — you cannot reply to a closed ticket.

**On success:**
- Creates a new `TicketMessage` record.
- Sets `is_support_team` based on whether the replying user is a support agent.
- Bumps `last_activity_at` on the parent ticket to now.
- If the replying user is a support agent AND the ticket status is `open`, auto-transition status to `in_progress`.

**Response `data`** — full updated `TicketResponse` including all messages and the newly added one. The frontend replaces its local state with this response — no separate refetch needed.

---

### 5. Upload attachment

```
POST /api/v1/support/attachments
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

**Request:** single file field named `file`.

**Response `data`:**

```json
{
  "id": "uuid",
  "filename": "screenshot.jpeg",
  "url": "https://minio.example.com/support-attachments/uuid.jpeg",
  "size_bytes": 614400,
  "content_type": "image/jpeg",
  "created_at": "2026-01-10T10:00:00Z"
}
```

The frontend sends this before submitting the reply. It collects the returned `id` values and passes them in `attachment_ids` when calling the reply endpoint.

**Notes:**
- Store the file in MinIO under a bucket like `support-attachments` (separate from profile avatars).
- The `url` needs to be accessible by the user's browser — use a public bucket policy or generate a long-lived presigned URL (e.g. 7 days).
- Reject files larger than a reasonable limit (e.g. 10 MB) with `413`.
- The attachment record exists independently until it's linked to a message via `attachment_ids` in the reply. You can optionally run a cleanup job for orphaned attachments older than 24 hours.

---

## Database schema (suggested)

```sql
-- Tickets
CREATE TABLE support_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    display_id      TEXT UNIQUE NOT NULL,          -- "Stk-1001"
    user_id         UUID NOT NULL REFERENCES users(id),
    subject         TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'open',  -- open | in_progress | closed
    priority        TEXT NOT NULL DEFAULT 'low',   -- low | medium | high
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Messages
CREATE TABLE support_ticket_messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id       UUID NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    author_id       UUID NOT NULL REFERENCES users(id),
    is_support_team BOOLEAN NOT NULL DEFAULT false,
    body            TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Attachments
CREATE TABLE support_attachments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id      UUID REFERENCES support_ticket_messages(id) ON DELETE CASCADE,
    uploader_id     UUID NOT NULL REFERENCES users(id),
    filename        TEXT NOT NULL,
    url             TEXT NOT NULL,
    size_bytes      BIGINT NOT NULL,
    content_type    TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Sequential display_id counter
CREATE SEQUENCE support_ticket_seq START 1001;
```

`display_id` generation on insert: `'Stk-' || nextval('support_ticket_seq')`.

---

## Auth / access control summary

| Route | Who can call it |
|---|---|
| `GET /tickets` | Any authenticated user — returns only their own tickets |
| `GET /tickets/:id` | Ticket creator only |
| `POST /tickets` | Any authenticated user |
| `POST /tickets/:id/reply` | Ticket creator OR support agent |
| `POST /attachments` | Any authenticated user |

Support agent = any user with `is_admin: true` for now, unless you add a dedicated support role later.

---

## Status transitions

```
open ──(support agent replies)──► in_progress ──(explicitly closed)──► closed
 │                                                                          ▲
 └──────────────────────────────(directly close)─────────────────────────┘
```

- `open → in_progress`: automatic when a support agent sends the first reply
- `→ closed`: explicit action (not yet in the frontend UI — frontend just hides the reply bar when status is `closed`; closing is currently an admin/backend action)
- No transitions back from `closed`.

---

## Error codes the frontend handles

| HTTP | Meaning | Frontend behaviour |
|---|---|---|
| `400` | Validation failure | Shows server message if present |
| `401` | Token expired/missing | Axios interceptor triggers token refresh, then retries |
| `403` | Not your ticket | Shows "not found" state (same as 404, no leaking) |
| `404` | Ticket doesn't exist | Shows "Ticket not found" empty state |
| `413` | File too large | Show upload error inline |
| `5xx` | Server error | Console error, no crash |
