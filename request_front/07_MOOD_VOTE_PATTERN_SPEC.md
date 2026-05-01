# Mood Vote Pattern — Backend Spec

The "Vote Pattern" chart in the Team Mood section shows pleasantness and energy trends across Mon–Fri. Right now we fake the chart by applying `Math.sin` / `Math.cos` offsets to the weekly average to generate fake curves. We need real per-day data to make this chart honest.

---

## What we need

A new query parameter on the weekly analysis endpoint, OR a dedicated endpoint, that returns day-by-day averages for the current week.

### Option A — Extend the existing endpoint (preferred)

```
GET /api/v1/workspaces/:workspace_id/mood/analysis/weekly?breakdown=daily
Authorization: Bearer <token>   (admin only)
```

When `breakdown=daily` is passed, include a `daily_breakdown` array in the response:

```json
{
  "period": "weekly",
  "start_date": "2026-04-28",
  "end_date": "2026-05-02",
  "total_entries": 42,
  "average_x": 6.2,
  "average_y": 7.1,
  "mood_name": "Engaged",
  "distribution": { ... },
  "member_moods": [ ... ],
  "daily_breakdown": [
    { "date": "2026-04-28", "day": "Mon", "average_x": 5.8, "average_y": 6.9, "entry_count": 7 },
    { "date": "2026-04-29", "day": "Tue", "average_x": 6.1, "average_y": 7.3, "entry_count": 9 },
    { "date": "2026-04-30", "day": "Wed", "average_x": 6.5, "average_y": 7.0, "entry_count": 8 },
    { "date": "2026-05-01", "day": "Thu", "average_x": 6.4, "average_y": 7.4, "entry_count": 10 },
    { "date": "2026-05-02", "day": "Fri", "average_x": 6.0, "average_y": 6.8, "entry_count": 8 }
  ]
}
```

**Field notes:**
- Always 5 entries, Mon–Fri of the current ISO week.
- Days with zero check-ins: include the entry with `average_x: null`, `average_y: null`, `entry_count: 0`. Don't skip them — the frontend needs a fixed 5-slot array to map to the chart.
- `day` string is for convenience — `"Mon"` through `"Fri"`. We can derive it from `date` too, just easier if you include it.

### Option B — Separate endpoint

```
GET /api/v1/workspaces/:workspace_id/mood/analysis/daily
Authorization: Bearer <token>   (admin only)
```

Same response shape as `daily_breakdown` above, but as the root `data` array.

Either option is fine with us. Option A is slightly preferred since it saves the frontend from making two requests.

---

## My Mood version (member-level)

We also need the same breakdown for an individual user's own mood history — used in the "My Mood Pattern" spike charts.

```
GET /api/v1/workspaces/:workspace_id/mood/me?breakdown=daily
Authorization: Bearer <token>
```

Returns the authenticated user's own daily averages for the current week:

```json
{
  "daily_breakdown": [
    { "date": "2026-04-28", "day": "Mon", "average_x": 6.0, "average_y": 7.2, "entry_count": 2 },
    { "date": "2026-04-29", "day": "Tue", "average_x": null, "average_y": null, "entry_count": 0 },
    { "date": "2026-04-30", "day": "Wed", "average_x": 7.1, "average_y": 8.0, "entry_count": 3 },
    { "date": "2026-05-01", "day": "Thu", "average_x": 5.5, "average_y": 6.0, "entry_count": 1 },
    { "date": "2026-05-02", "day": "Fri", "average_x": null, "average_y": null, "entry_count": 0 }
  ]
}
```

Same rules: 5 entries always, nulls for days with no data.

---

## What the frontend does with this

- **Team Vote Pattern chart** — replaces the fake sin/cos curve with real `average_x` (energy) and `average_y` (pleasantness) per day.
- **My Mood spike charts** — two separate BarCharts bucketed by time of day. The daily breakdown feeds the same charts at a coarser granularity until we have per-hour data.
- Null entries render as gaps in the chart (recharts supports null values as gap points in line/bar charts natively).

---

## Hourly breakdown (future / nice to have)

The "My Mood Pattern" design spec shows check-ins bucketed into 5 time slots: `6:00am`, `9:00am`, `12:00pm`, `6:00pm`, `12:00am`. Right now we fabricate these too.

When you're ready to add this, a `breakdown=hourly` param on the same endpoint returning:

```json
[
  { "slot": "6:00am",  "hour_range": "04:00-08:59", "average_x": 5.0, "average_y": 6.2 },
  { "slot": "9:00am",  "hour_range": "09:00-11:59", "average_x": 7.1, "average_y": 7.8 },
  { "slot": "12:00pm", "hour_range": "12:00-17:59", "average_x": 6.5, "average_y": 7.0 },
  { "slot": "6:00pm",  "hour_range": "18:00-21:59", "average_x": 5.8, "average_y": 6.5 },
  { "slot": "12:00am", "hour_range": "22:00-03:59", "average_x": 4.0, "average_y": 4.5 }
]
```

Not urgent — daily breakdown unblocks us for the current sprint.
