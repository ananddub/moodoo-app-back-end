# Mood Tags — Backend Spec

We collect mood tags on every check-in (words like "Anxious", "Focused", "Overwhelmed", etc. that describe the feeling behind the x/y coordinates). Right now we silently discard them because `POST /workspaces/:id/mood` doesn't accept them. We need this stored and returned.

---

## What needs to change

### 1. Accept tags on mood submission

```
POST /api/v1/workspaces/:workspace_id/mood
Authorization: Bearer <token>
Content-Type: application/json
```

**Current request body:**
```json
{ "x": 7, "y": 8 }
```

**New request body:**
```json
{
  "x": 7,
  "y": 8,
  "tags": ["Focused", "Motivated"]
}
```

- `tags` — optional string array, max 5 tags per submission, each tag max 50 chars.
- If `tags` is omitted or empty `[]`, treat as no tags (no error).
- Reject if `tags` has more than 5 entries → `400 "maximum 5 tags allowed"`.

**Response `data`** — same `MoodResponse` shape, now including tags:

```json
{
  "id": 123,
  "mood_name": "Focused Flow",
  "x": 7,
  "y": 8,
  "tags": ["Focused", "Motivated"],
  "created_at": "2026-05-01T10:00:00Z"
}
```

---

### 2. Return tags in mood history

```
GET /api/v1/workspaces/:workspace_id/mood/me
```

Each entry in the array must include the `tags` field:

```json
[
  {
    "id": 123,
    "mood_name": "Focused Flow",
    "x": 7,
    "y": 8,
    "tags": ["Focused", "Motivated"],
    "created_at": "2026-05-01T10:00:00Z"
  }
]
```

If a historical entry has no tags, return `"tags": []` — not `null`.

---

### 3. Return tags in team analysis (nice to have)

In `GET /workspaces/:id/mood/analysis/weekly`, it would be useful to see the most-used tags across the team:

```json
{
  "period": "weekly",
  "total_entries": 42,
  "average_x": 6.2,
  "average_y": 7.1,
  "mood_name": "Engaged",
  "top_tags": ["Focused", "Anxious", "Motivated"],
  "distribution": { ... },
  "member_moods": [ ... ]
}
```

`top_tags` — top 3–5 most-submitted tags across the team for the period. Optional for now, but would let us display "Your team is feeling: Focused, Anxious, Motivated" in the UI instead of hardcoded copy.

---

## Database

Simplest schema — tags as an array column alongside the mood entry:

```sql
ALTER TABLE mood_entries ADD COLUMN tags TEXT[] NOT NULL DEFAULT '{}';
```

Or a normalised junction table if you plan to query/aggregate tags heavily:

```sql
CREATE TABLE mood_entry_tags (
    entry_id BIGINT NOT NULL REFERENCES mood_entries(id) ON DELETE CASCADE,
    tag      TEXT NOT NULL,
    PRIMARY KEY (entry_id, tag)
);

CREATE INDEX mood_entry_tags_tag ON mood_entry_tags(tag);
```

Either approach works — use whatever fits your existing schema. Just let us know which field name you use.

---

## Frontend type update (we'll do this once you confirm)

```typescript
export interface MoodResponse {
  id?: number;
  mood_name?: string;
  x?: number;
  y?: number;
  tags?: string[];        // ← new
  created_at?: string;
}
```

---

## Tags the frontend currently sends

The UI currently offers these tags depending on where the mood lands on the x/y plane. No fixed enum — users can see different subsets. We send them as plain strings, no IDs needed.

Examples: `"Focused"`, `"Anxious"`, `"Motivated"`, `"Overwhelmed"`, `"Calm"`, `"Drained"`, `"Excited"`, `"Frustrated"`, `"Grateful"`, `"Tense"`.

No need to validate against a fixed list on the backend — store whatever string the client sends (within the char limit).
