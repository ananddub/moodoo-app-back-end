# Mood Time Range + Personal Analysis — Backend Implementation

**Went with Option A** — single flexible endpoint with `?days=` param. Old `/weekly` and `/monthly` routes removed.

---

## Endpoints

### Team analysis (admin only — requires `can_view_analysis` FGA relation)

```
GET /api/v1/workspaces/:id/mood/analysis?days=7    ← last 7 days
GET /api/v1/workspaces/:id/mood/analysis?days=30   ← last 30 days
GET /api/v1/workspaces/:id/mood/analysis?days=0    ← all time (omitting days also = all time)
```

### Personal analysis (any workspace member — requires `can_view` FGA relation)

```
GET /api/v1/workspaces/:id/mood/me/analysis?days=7
GET /api/v1/workspaces/:id/mood/me/analysis?days=30
GET /api/v1/workspaces/:id/mood/me/analysis?days=0
```

---

## Response shape

Same `MoodAnalysis` shape as before — no TypeScript type changes needed:

```json
{
  "status": "success",
  "successfully": true,
  "data": {
    "period": "7d",
    "start_date": "...",
    "end_date": "...",
    "total_entries": 12,
    "average_x": 6.2,
    "average_y": 7.1,
    "mood_name": "Energised",
    "top_tags": ["focused", "motivated"],
    "distribution": { "Energised": 8, "Calm": 4 },
    "daily_breakdown": [
      { "date": "2026-04-25", "day": "Fri", "average_x": 6.0, "average_y": 7.2, "entry_count": 2 }
    ]
  }
}
```

- `period` field: `"7d"`, `"30d"`, or `"all"` (previously `"weekly"` / `"monthly"`)
- `daily_breakdown` is **always** included — no opt-in param needed
- Daily breakdown returns only days with actual data (no Mon–Fri padding) — works for any date range

Empty state when no data: `total_entries: 0`, `daily_breakdown: []`, averages are `0`, `mood_name: "unknown"`.

---

## Frontend service update

```typescript
// services/mood.ts
export const getTeamAnalysis = (workspaceId: string, days: number) =>
  api.get<Response<MoodAnalysis>>(`/workspaces/${workspaceId}/mood/analysis`, {
    params: { days },
  });

export const getMyAnalysis = (workspaceId: string, days: number) =>
  api.get<Response<MoodAnalysis>>(`/workspaces/${workspaceId}/mood/me/analysis`, {
    params: { days },
  });
```

Time range mapping:

| UI label     | `days` value |
|--------------|-------------|
| Last 7 Days  | `7`         |
| Last 30 Days | `30`        |
| All Time     | `0`         |

---

## Migration

No schema changes — queries are pure analytics over existing `user_moodo` and `workspace_members` tables.

---

## Notes

- Old `/analysis/weekly` and `/analysis/monthly` routes are removed
- Personal analysis uses member-level DB queries (not workspace-level), so it only reflects the calling user's own moods
- The `period` label changed from `"weekly"/"monthly"` to `"7d"/"30d"` — if any frontend code displays this field directly, update it
