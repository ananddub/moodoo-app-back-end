# Resource URL Issue — Frontend Report

## Summary

Resources shared by admins are not navigating when clicked in the **Find Inspiration** modal (shown to members after a low-mood check-in).

---

## Root Cause

The resource record `"Shared Uplift"` (and potentially others) has `url: null` in the database. The frontend receives the record from `GET /api/v1/resources?workspace_id=...` with a null `url` field, so there is nothing to link to.

**Console log output from the modal:**
```
[FindInspiration] Resources loaded: [{ id: "...", name: "Shared Uplift", url: null, type: "..." }]
```

---

## What We Need

### Option A — Validation on create/update (recommended)

Make `url` a **required field** on `POST /api/v1/resources`. If a resource has no URL it cannot be shared — a resource without a link is not useful to members.

**Request:**
```json
POST /api/v1/resources
{
  "name": "Shared Uplift",
  "type": "video",
  "workspace_id": "...",
  "url": "https://..."   ← required, reject if missing or empty
}
```

**Error response if url is missing:**
```json
{ "successfully": false, "message": "url is required" }   // 400
```

### Option B — Backfill existing records

For existing records where `url IS NULL`, either:
- Delete them, or
- Return them filtered out of `GET /resources` (`WHERE url IS NOT NULL AND url != ''`)

---

## Current Frontend Behaviour

- Cards with `url: null` show a red **"No link"** badge and are non-clickable (dimmed).
- Cards with a valid URL open in a new tab on click.
- Console logs the full resource list on modal open for debugging.

We will remove the debug badges once the backend enforces the URL requirement.

---

## Affected Endpoint

`GET /api/v1/resources` — response includes records with `url: null`

`POST /api/v1/resources` — does not currently validate `url` as required
