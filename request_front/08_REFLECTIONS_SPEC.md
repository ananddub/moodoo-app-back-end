# Reflections — Backend Spec

We have two places in the UI that reference a "Reflections" feature:

1. **Dashboard → My Mood section** — a "Micro Reflection" textarea where users jot down a brief private note alongside their mood check-in.
2. **Dashboard → Settings/Profile page** — a "Your Reflections" horizontal scroll gallery showing past reflections, with search.

Both are currently hollow — the textarea does nothing when submitted and the gallery always shows empty. We need the backend feature before we can wire them up.

---

## What a Reflection is

A reflection is a **short private text note** a user writes for themselves. It is:
- Always private — never visible to other members or admins.
- Associated with the user's mood at the time of writing (so we can show mood context in the gallery).
- Not the same as a mood check-in — a reflection is optional free text, no x/y coordinates.

---

## Routes

### 1. Create a reflection

```
POST /api/v1/users/me/reflections
Authorization: Bearer <token>
Content-Type: application/json
```

**Request body:**
```json
{
  "body": "Felt scattered this morning but found focus after lunch.",
  "workspace_id": "uuid"
}
```

- `body` — required, non-empty, max 1000 chars.
- `workspace_id` — required. Ties the reflection to the workspace context it was written in.

**Response `data`:**
```json
{
  "id": "uuid",
  "body": "Felt scattered this morning but found focus after lunch.",
  "workspace_id": "uuid",
  "mood_snapshot": {
    "mood_name": "Scattered",
    "x": 4,
    "y": 5
  },
  "created_at": "2026-05-01T14:30:00Z"
}
```

`mood_snapshot` — the user's most recent mood entry for that workspace at time of writing (or `null` if they haven't checked in yet that day). We use this to display a colour/label next to the reflection in the gallery. No need to require a prior check-in — just attach the latest if one exists.

---

### 2. List reflections

```
GET /api/v1/users/me/reflections?workspace_id=:workspace_id&limit=20&offset=0
Authorization: Bearer <token>
```

Returns the authenticated user's own reflections, newest first.

**Query params:**
- `workspace_id` — required. Reflections are scoped to a workspace.
- `limit` — optional, default 20, max 50.
- `offset` — optional, default 0. For pagination.
- `q` — optional search string. Match against `body` (case-insensitive substring match is fine).

**Response `data`:**
```json
{
  "reflections": [
    {
      "id": "uuid",
      "body": "Felt scattered this morning but found focus after lunch.",
      "mood_snapshot": {
        "mood_name": "Scattered",
        "x": 4,
        "y": 5
      },
      "created_at": "2026-05-01T14:30:00Z"
    }
  ],
  "total": 14,
  "has_more": false
}
```

Empty state: `{ "reflections": [], "total": 0, "has_more": false }` — not a 404.

---

### 3. Delete a reflection

```
DELETE /api/v1/users/me/reflections/:id
Authorization: Bearer <token>
```

Permanently deletes the reflection. Returns `404` if not found or not owned by the caller.

**Response:** `{ "successfully": true, "data": null }`

---

## What the frontend shows

### Micro Reflection textarea (My Mood section)

- User types a note and hits submit.
- Calls `POST /users/me/reflections` with the current `workspace_id`.
- On success: textarea clears, shows a brief "Saved" confirmation.
- On error: shows inline error message.
- No pagination needed here — just the write operation.

### Reflections gallery (Settings/Profile page)

- On page load: calls `GET /users/me/reflections?workspace_id=...&limit=20`.
- Renders each reflection as a card with the `body` excerpt, `mood_snapshot.mood_name` as a colour label, and the `created_at` date.
- Search bar calls the same endpoint with `?q=<search_term>`.
- Navigation arrows for pagination using `offset`.

---

## Privacy

- No endpoint should ever return another user's reflections regardless of admin status. The backend should enforce `user_id = authenticated_user_id` strictly.
- Reflections should not appear in any workspace analytics, team reports, or admin views.
- If we add data export later, reflections should be included only in the user's own export.

---

## Database schema (suggested)

```sql
CREATE TABLE user_reflections (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    body         TEXT NOT NULL,
    mood_name    TEXT,             -- snapshot from mood_entries at time of creation
    mood_x       NUMERIC,
    mood_y       NUMERIC,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX user_reflections_user_workspace ON user_reflections(user_id, workspace_id, created_at DESC);
CREATE INDEX user_reflections_body_search ON user_reflections USING gin(to_tsvector('english', body));
```

The GIN index supports the `?q=` search. If full-text search is overkill for now, a simple `ILIKE '%query%'` is fine to start.

---

## Auth / access control

| Route | Who |
|---|---|
| `POST /users/me/reflections` | Any authenticated user |
| `GET /users/me/reflections` | Any authenticated user — own reflections only |
| `DELETE /users/me/reflections/:id` | Owner only |

Admins have no special access. Not even workspace admins can read member reflections.
