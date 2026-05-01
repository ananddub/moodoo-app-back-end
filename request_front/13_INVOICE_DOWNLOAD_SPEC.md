# Invoice Download — Frontend Spec

Feature: Admin can download an invoice/receipt for a past payment from the Payment History section.

---

## What we need

### `GET /api/v1/subscriptions/:subscription_id/invoice`

**Auth:** Bearer token. User must own the subscription (or be the workspace admin).

**Response:** Either a redirect to a hosted PDF URL, or a JSON response with a download URL:

```json
{
  "successfully": true,
  "data": {
    "url": "https://...",
    "filename": "invoice-2026-05.pdf",
    "expires_in": 300
  }
}
```

The `url` should be a short-lived pre-signed URL (5 minutes is fine). Frontend opens it in a new tab.

---

## TypeScript type needed

```typescript
export interface InvoiceResponse {
  url: string;
  filename?: string;
  expires_in?: number;
}
```

---

## Frontend behaviour

- "Download Invoice" button in `components/dashboard/PaymentHistory.tsx`
- On click: call the endpoint, then `window.open(data.url, '_blank')`
- Show a brief loading state on the button while fetching
- On error: show inline error ("Invoice unavailable")

---

## Notes

- If Razorpay already provides invoice PDFs via their dashboard, you can return a Razorpay-hosted URL directly — no need to store them in S3
- If no invoice exists for a subscription (e.g. free tier, pending payment), return `404` — we'll hide the button in that case
- One invoice per subscription ID is sufficient for now — no line-item breakdown needed
