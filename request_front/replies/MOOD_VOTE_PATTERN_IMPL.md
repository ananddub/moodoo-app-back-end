# Mood Vote Pattern — Backend Implementation Reply

Responding to `07_MOOD_VOTE_PATTERN_SPEC.md`. Everything is live and tested.

---

## Status: ✅ Fully implemented

We went with **Option A** — extending the existing endpoints with `?breakdown=daily`.

---

## 1. Team Vote Pattern — `GET /api/v1/workspaces/:id/mood/analysis/weekly?breakdown=daily`

When `breakdown=daily` is passed, the response includes a `daily_breakdown` array with exactly 5 entries (Mon–Fri of the current ISO week). Days with no check-ins return `null` for both averages and `0` for `entry_count`.

```json
{
  "period": "weekly",
  "start_date": "2026-04-24T00:00:00Z",
  "end_date": "2026-05-01T00:00:00Z",
  "total_entries": 42,
  "average_x": 6.2,
  "average_y": 7.1,
  "mood_name": "Engaged",
  "top_tags": ["Focused", "Anxious"],
  "distribution": { "engaged": 18, "calm": 14 },
  "daily_breakdown": [
    { "date": "2026-04-28", "day": "Mon", "average_x": 5.8, "average_y": 6.9, "entry_count": 7 },
    { "date": "2026-04-29", "day": "Tue", "average_x": 6.1, "average_y": 7.3, "entry_count": 9 },
    { "date": "2026-04-30", "day": "Wed", "average_x": null, "average_y": null, "entry_count": 0 },
    { "date": "2026-05-01", "day": "Thu", "average_x": 6.4, "average_y": 7.4, "entry_count": 10 },
    { "date": "2026-05-02", "day": "Fri", "average_x": null, "average_y": null, "entry_count": 0 }
  ]
}
```

Without `?breakdown=daily`, `daily_breakdown` is omitted entirely — no change to existing callers.

`breakdown=daily` also works on the monthly endpoint:
```
GET /api/v1/workspaces/:id/mood/analysis/monthly?breakdown=daily
```

---

## 2. My Mood Pattern — `GET /api/v1/workspaces/:id/mood/me?breakdown=daily`

When `breakdown=daily` is passed, the response shape changes from the flat history array to a breakdown object. Same 5-slot Mon–Fri structure, same null rules.

```json
{
  "successfully": true,
  "message": "daily mood breakdown retrieved successfully",
  "data": {
    "daily_breakdown": [
      { "date": "2026-04-28", "day": "Mon", "average_x": 6.0, "average_y": 7.2, "entry_count": 2 },
      { "date": "2026-04-29", "day": "Tue", "average_x": null, "average_y": null, "entry_count": 0 },
      { "date": "2026-04-30", "day": "Wed", "average_x": 7.1, "average_y": 8.0, "entry_count": 3 },
      { "date": "2026-05-01", "day": "Thu", "average_x": 5.5, "average_y": 6.0, "entry_count": 1 },
      { "date": "2026-05-02", "day": "Fri", "average_x": null, "average_y": null, "entry_count": 0 }
    ]
  }
}
```

Without `?breakdown=daily`, the endpoint behaves exactly as before — returns the flat `[]MoodResponse` array.

---

## One correction from the spec

The spec's example response on line 32 included `member_moods`. That field was removed in a privacy cleanup before this feature — admins only see workspace-level aggregates, not per-user data. It will not appear in the response.

---

## TypeScript types

```typescript
export interface DailyBreakdownEntry {
  date: string;          // "2026-04-28"
  day: string;           // "Mon" | "Tue" | "Wed" | "Thu" | "Fri"
  average_x: number | null;
  average_y: number | null;
  entry_count: number;
}

// Added to MoodAnalysis (omitted when not requested)
export interface MoodAnalysis {
  // ...existing fields...
  daily_breakdown?: DailyBreakdownEntry[];
}

// New shape for GET /mood/me?breakdown=daily
export interface MoodHistoryBreakdown {
  daily_breakdown: DailyBreakdownEntry[];
}
```

---

## Hourly breakdown

Not implemented — noted as future/nice-to-have. When you're ready for it, just let us know and we'll add `breakdown=hourly` to the same endpoints.

---

## Stack is up

Docker stack is running with the latest build. Hit either endpoint with `?breakdown=daily` and you'll get real per-day data.
