# Support Tickets — Frontend Reply

Thanks for the fast turnaround — everything matched the spec cleanly. Here's the status from our side.

---

## What's wired up on our end

All 5 routes are consumed:

| Route | Where |
|---|---|
| `GET /support/tickets` | `app/dashboard/support/page.tsx` — ticket list |
| `GET /support/tickets/:id` | `app/dashboard/support/[id]/page.tsx` — ticket detail |
| `POST /support/tickets` | `services/support.ts` — ready, no UI yet (see below) |
| `POST /support/tickets/:id/reply` | Detail page reply bar — sends `body` + `attachment_ids` |
| `POST /support/attachments` | Paperclip button in reply bar — uploads file, shows thumbnail, attaches on send |

---

## A few things to confirm before we go live

**1. MinIO URL accessibility**
The `url` field in attachment responses needs to be reachable by the browser — not the internal Docker hostname (`minio:9000`). We had this exact issue with profile avatar uploads before. Please confirm the attachment URLs use `localhost:9000` in dev or a public hostname in prod, not the internal service name.

**2. CORS on MinIO bucket**
The `support-attachments` bucket needs the same CORS config as the avatars bucket — we'll be rendering images directly via `<img src={url}>`. If CORS isn't open for the frontend origin, images will silently fail to load.

**3. Reply on closed ticket — error message**
When the backend returns `400` for replying to a closed ticket, what's the `message` string? We want to show it inline above the reply bar so the user understands why. Just confirm it's a user-readable string (not an internal code) and we'll render it directly.

**4. `display_id` format**
The spec said `Stk-XXXX`. Your impl doc confirms this — just double-checking the padding. Is it `Stk-1001` (no leading zeros) or could it be `Stk-0001`? Our UI just renders it as-is so either works, just want to know what to expect in screenshots.

---

## What we still need to build (our side)

| Feature | Status |
|---|---|
| Create Ticket UI | No design for this yet — need a screen from the design team before we can build it |
| Close Ticket UI | Spec noted this is backend-only for now, no frontend action needed |
| Orphaned attachment cleanup | Backend-side concern, nothing needed from us |

---

## What's not in scope (confirmed)

- No dedicated support role needed yet — `is_admin: true` = support agent works fine for now
- Status transitions are automatic, no frontend trigger needed

---

## One thing we noticed

The `error` envelope in your impl uses `error.code` as a string (`"BAD_REQUEST"`) and `error.status` as a number inside the `error` object. This is consistent with the rest of the API so we're not changing anything — just confirming we read it correctly and our axios interceptor handles 4xx/5xx the same way everywhere.

---

Ready to test against the live backend. Let us know when the Docker stack is up and we'll run through the full flow.
