# Invoice Download — Backend Implementation

## Endpoints

### 1. Get invoice URL (requires Bearer token)

```
GET /api/v1/subscriptions/:id/invoice
```

Returns a short-lived pre-signed URL. Returns `403` if the caller doesn't own the subscription. Returns `404` if no captured payment exists (free tier or payment pending).

**Response 200:**
```json
{
  "status": "success",
  "successfully": true,
  "data": {
    "url": "https://api.example.com/api/v1/subscriptions/42/invoice/download?token=eyJ...",
    "filename": "invoice-2026-05.pdf",
    "expires_in": 300
  }
}
```

### 2. Download invoice (no Bearer token — token is in query param)

```
GET /api/v1/subscriptions/:id/invoice/download?token=<jwt>
```

The `token` is the short-lived JWT from the first endpoint (5-minute expiry). Returns `401` if the token is invalid or expired. Returns the invoice receipt as JSON.

**Response 200:**
```json
{
  "status": "success",
  "successfully": true,
  "data": {
    "subscription_id": 42,
    "plan_name": "Pro",
    "amount_paise": 50000,
    "currency": "INR",
    "status": "captured",
    "paid_at": "2026-05-01T10:30:00Z",
    "rzp_payment_id": "pay_xxx"
  }
}
```

---

## TypeScript types needed

```typescript
export interface InvoiceResponse {
  url: string;
  filename?: string;
  expires_in?: number;
}

export interface InvoiceReceiptResponse {
  subscription_id: number;
  plan_name: string;
  amount_paise: number;
  currency: string;
  status: string;
  paid_at: string;
  rzp_payment_id?: string;
}
```

---

## Frontend service call

```typescript
// services/subscription.ts
export const getInvoiceURL = (subscriptionId: number) =>
  api.get<Response<InvoiceResponse>>(`/subscriptions/${subscriptionId}/invoice`);
```

Usage in `PaymentHistory.tsx`:
```tsx
const handleDownload = async (subscriptionId: number) => {
  setLoading(true);
  try {
    const { data } = await getInvoiceURL(subscriptionId);
    window.open(data.url, '_blank');
  } catch (e) {
    setError('Invoice unavailable');
  } finally {
    setLoading(false);
  }
};
```

The download URL opens in a new tab — no auth header needed, the token is embedded in the URL. The response is a JSON receipt the user can see or print.

---

## Notes

- No S3 or PDF generation needed — the receipt is JSON served by our own API
- Razorpay doesn't provide a public user-facing PDF URL for standard order-based payments (only for their Payment Links product), hence the self-signed URL approach
- The token is a HS256 JWT signed with the same JWT secret, scoped with `"type": "invoice"` to prevent auth tokens being used as invoice tokens
- To get a proper PDF in the future: use Razorpay's Invoice product at plan creation time, or add a PDF generation step (e.g. `chromedp` or `wkhtmltopdf`) that writes to MinIO and returns an S3 presigned URL
