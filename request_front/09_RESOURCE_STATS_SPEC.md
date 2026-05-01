# Resource Stats — Backend Spec

The Settings/Profile page shows a stats grid with three tiles: **Check-ins**, **Shared Resources**, and **Consumed Resources**. Check-ins is already live. The other two are hardcoded `0` with `// Feature coming soon` comments in the frontend code.

We need two counts from the backend to fill these in.

---

## What the numbers mean

| Stat | Definition |
|---|---|
| **Shared Resources** | How many resources this user has created/shared via `POST /resources` |
| **Consumed Resources** | How many resources this user has opened/clicked (i.e., engaged with in the Find Inspiration modal) |

---

## Option A — Add counts to an existing endpoint (preferred)

Extend `GET /api/v1/users/me` (or whatever the profile/me endpoint is) to include resource stats in its response:

```json
{
  "id": "uuid",
  "name": "Amit Sharma",
  "email": "amit@example.com",
  "avatar_url": "...",
  "bio": "...",
  "resource_stats": {
    "shared_count": 4,
    "consumed_count": 12
  },
  "created_at": "..."
}
```

This way the frontend gets everything in one request on profile load.

---

## Option B — Dedicated stats endpoint

```
GET /api/v1/users/me/stats?workspace_id=:workspace_id
Authorization: Bearer <token>
```

**Response `data`:**
```json
{
  "checkin_count": 47,
  "shared_resource_count": 4,
  "consumed_resource_count": 12
}
```

`workspace_id` is optional — if omitted, return counts across all workspaces.

---

## Tracking "Consumed Resources" (consumed_count)

The `shared_count` is easy — it's just `COUNT(*)` on the resources table where `created_by = user_id`.

For `consumed_count` we need a way to record when a user clicks/opens a resource. Two approaches:

### Approach 1 — Log endpoint (minimal)

```
POST /api/v1/resources/:id/view
Authorization: Bearer <token>
```

No request body. Records that the authenticated user viewed this resource. Idempotent — viewing the same resource multiple times in a session counts once per day (or always, your call).

**Response:** `{ "successfully": true, "data": null }`

The frontend calls this when a user clicks a resource card in `FindInspirationModal`.

`consumed_count` = `COUNT(DISTINCT resource_id)` from this log table for the user, OR `COUNT(*)` if you want raw views. Either is fine — let us know what semantics you use so we label it correctly in the UI.

### Approach 2 — Count on read

Track views as a simple counter on the resource record (`view_count INT DEFAULT 0`) and a separate user-resource join table. We lean toward Approach 1 (log endpoint) since it gives us richer data later (e.g., "most popular resources" for admins).

---

## Database schema (suggested for view logging)

```sql
CREATE TABLE resource_views (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_id  UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    viewed_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX resource_views_user ON resource_views(user_id, workspace_id);
```

---

## Frontend integration plan

Once you confirm the approach:

1. On `FindInspirationModal` open → cards load as normal.
2. On card click → fire `POST /resources/:id/view` in the background (don't block navigation).
3. On Settings/Profile page load → fetch stats and display real counts instead of `0`.

---

## Priority

`shared_count` is higher priority than `consumed_count` — the shared count is purely a read from existing data (no schema change needed). `consumed_count` requires the view logging. We can ship shared count first if that's easier.
