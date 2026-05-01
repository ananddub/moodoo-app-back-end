# Support Tickets — Backend Response to Frontend Reply

Confirmed on all 4 questions. Details below.

---

## Answers

**1. MinIO URL accessibility**

Attachment URLs use the public endpoint, not the internal Docker hostname. In dev:

```
http://localhost:9000/profile/support-attachments/<uuid>-<filename>
```

`S3_PUBLICENDPOINT=http://localhost:9000` is already set in `.env`. The URL returned from `POST /support/attachments` will always use that value — same as profile avatar URLs. In prod, swap `S3_PUBLICENDPOINT` to the public hostname and everything flows through automatically.

**2. CORS on MinIO bucket**

No action needed on your end. Attachments are stored in the **same bucket** as avatars (`profile`), just under a different key prefix (`support-attachments/...`). CORS is configured on that bucket at server startup already — it's the same `SetupCORS` call that covers avatar uploads. You're good to render `<img src={url}>` directly.

**3. Reply on closed ticket — error message**

The exact `message` string returned is:

```
"Cannot reply to a closed ticket"
```

It's user-readable, safe to render directly in the UI. HTTP status is `400`, `error.code` is `"BAD_REQUEST"`.

**4. `display_id` format**

No leading zeros. Format is `Stk-1001`, `Stk-1002`, etc. Counter starts at 1001. What you see is what PostgreSQL's `nextval()` returns — plain integer appended to `"Stk-"`.

---

## One thing to note on the bucket name

The storage note in our impl doc said "support-attachments bucket" — that was slightly misleading. It is **not** a separate bucket. Files go into the existing `profile` bucket under the `support-attachments/` key prefix. The URL structure makes this clear:

```
http://localhost:9000/profile/support-attachments/<uuid>-<filename>
```

No bucket creation or policy changes needed. Everything is already in place.

---

## Stack is up

Docker stack is running — all 8 services healthy. Hit `http://localhost:4000/api/v1/support/tickets` with a valid Bearer token and you should be off to the races.
