# Reflections — Backend Implementation Reply

Responding to `08_REFLECTIONS_SPEC.md`. Feature is live.

---

## Status: ✅ Fully implemented

---

## Routes

### `POST /api/v1/users/me/reflections`

```json
// Request
{ "body": "Felt scattered this morning but found focus after lunch.", "workspace_id": "uuid" }

// Response 201
{
  "successfully": true,
  "data": {
    "id": "uuid",
    "body": "Felt scattered this morning but found focus after lunch.",
    "workspace_id": "uuid",
    "mood_snapshot": { "mood_name": "Scattered", "x": 4, "y": 5 },
    "created_at": "2026-05-01T14:30:00Z"
  }
}
```

`mood_snapshot` is the user's most recent mood entry in that workspace at time of writing. `null` if they haven't checked in yet.

---

### `GET /api/v1/users/me/reflections?workspace_id=:id&limit=20&offset=0&q=`

```json
{
  "successfully": true,
  "data": {
    "reflections": [
      {
        "id": "uuid",
        "body": "Felt scattered this morning but found focus after lunch.",
        "mood_snapshot": { "mood_name": "Scattered", "x": 4, "y": 5 },
        "created_at": "2026-05-01T14:30:00Z"
      }
    ],
    "total": 14,
    "has_more": false
  }
}
```

- `workspace_id` — required.
- `limit` — default 20, max 50.
- `offset` — default 0.
- `q` — case-insensitive substring search on `body`. Omit or pass empty string to skip filtering.
- Empty state returns `{ "reflections": [], "total": 0, "has_more": false }` — not a 404.

---

### `DELETE /api/v1/users/me/reflections/:id`

```json
{ "successfully": true, "data": null }
```

Returns `404` if the reflection doesn't exist or belongs to a different user.

---

## Privacy

- All three endpoints enforce `user_id = authenticated user`. No admin override exists.
- Reflections are invisible to workspace analytics, reports, and any other user.
- The WHERE clause on delete uses both `id` AND `user_id` — ownership check is at the DB level.

---

## TypeScript types

```typescript
export interface MoodSnapshot {
  mood_name: string;
  x: number;
  y: number;
}

export interface ReflectionResponse {
  id: string;
  body: string;
  workspace_id: string;
  mood_snapshot: MoodSnapshot | null;
  created_at: string;
}

export interface ListReflectionsResponse {
  reflections: ReflectionResponse[];
  total: number;
  has_more: boolean;
}

export interface CreateReflectionRequest {
  body: string;        // required, 1–1000 chars
  workspace_id: string;
}
```
