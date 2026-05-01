# Mood Time Range + Personal Analysis — Frontend Spec

Two related asks bundled because they share the same pattern.

---

## Problem

### 1. Team analysis endpoints are fixed to "weekly" / "monthly"

`GET /workspaces/:id/mood/analysis/weekly` and `/monthly` are two separate routes. The UI has three time range options — Last 7 Days, Last 30 Days, All Time — but we can only map two of them. "All Time" has no endpoint.

### 2. Personal analysis doesn't exist

For the user's own "My Mood" section, we currently call `GET /workspaces/:id/mood/me` which returns raw `MoodResponse[]`. That's enough to plot a scatter chart but not enough to show averages, mood name, or top tags filtered to a time window. The time filter dropdown on the My Mood panel currently does nothing because we have no personal analysis endpoint.

---

## What we need

### Option A — Preferred: single flexible endpoint with a `days` param

Replace (or alias) the two fixed team routes with one:

```
GET /api/v1/workspaces/:workspace_id/mood/analysis?days=7
GET /api/v1/workspaces/:workspace_id/mood/analysis?days=30
GET /api/v1/workspaces/:workspace_id/mood/analysis?days=0   ← 0 or omit = all time
```

And add the same pattern for personal analysis:

```
GET /api/v1/workspaces/:workspace_id/mood/me/analysis?days=7
GET /api/v1/workspaces/:workspace_id/mood/me/analysis?days=30
GET /api/v1/workspaces/:workspace_id/mood/me/analysis?days=0
```

### Option B — Keep existing routes, add a third

Keep `/analysis/weekly` and `/analysis/monthly` as-is, add:

```
GET /api/v1/workspaces/:workspace_id/mood/analysis/all
GET /api/v1/workspaces/:workspace_id/mood/me/analysis/weekly
GET /api/v1/workspaces/:workspace_id/mood/me/analysis/monthly
GET /api/v1/workspaces/:workspace_id/mood/me/analysis/all
```

We're fine with either option. Tell us which you prefer.

---

## Response shape

Personal analysis should return the same `MoodAnalysis` shape the team endpoints already return:

```json
{
  "successfully": true,
  "data": {
    "period": "weekly",
    "start_date": "2026-04-24",
    "end_date": "2026-05-01",
    "total_entries": 12,
    "average_x": 6.2,
    "average_y": 7.1,
    "mood_name": "Energised",
    "top_tags": ["focused", "motivated"],
    "daily_breakdown": [
      { "date": "2026-04-25", "day": "Fri", "average_x": 6.0, "average_y": 7.2, "entry_count": 2 },
      ...
    ]
  }
}
```

- Always include `daily_breakdown` — the chart needs it.
- `mood_name` on personal analysis = mood quadrant name for the user's average position.
- Empty state: `{ "total_entries": 0, "daily_breakdown": [], ... }` — not a 404.

---

## TypeScript (no changes needed)

The existing `MoodAnalysis` type in `types/api.ts` already covers this shape. No new types required.

---

## Time range mapping on the frontend

| UI label | `days` param (Option A) | fixed route (Option B) |
|----------|------------------------|------------------------|
| Last 7 Days | `?days=7` | `/weekly` |
| Last 30 Days | `?days=30` | `/monthly` |
| All Time | `?days=0` | `/all` |

---

## Priority

Personal analysis (`/mood/me/analysis`) is the higher priority — it unblocks the "My Mood" time filter which every user sees. The "All Time" team range is nice-to-have.
