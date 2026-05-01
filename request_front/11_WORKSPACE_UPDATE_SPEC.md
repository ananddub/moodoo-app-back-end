# Workspace Update — Frontend Spec

Feature: Admin can update their workspace name and employee size from the Profile/Settings page.

---

## What we need

### `PATCH /api/v1/workspaces/:workspace_id`

**Auth:** Admin only. Return `403` if caller is not the workspace admin.

**Request body (all fields optional — only send what changed):**

```json
{
  "name": "Acme Corp",
  "employee_range": "10 - 50"
}
```

- `name` — workspace display name, 1–100 chars
- `employee_range` — one of: `"1 - 10"`, `"10 - 50"`, `"50 - 100"`, `"100 - 500"`, `"500+"`

**Response 200:**

```json
{
  "successfully": true,
  "data": {
    "id": "uuid",
    "name": "Acme Corp",
    "slug": "acme-corp",
    "employee_range": "10 - 50",
    "is_active": true,
    "created_at": "...",
    "updated_at": "..."
  }
}
```

Return `400` if `name` is empty or `employee_range` is not one of the allowed values.

---

## TypeScript type change needed

Add `employee_range` to the existing `WorkspaceResponse` type:

```typescript
export interface WorkspaceResponse {
  // ... existing fields ...
  employee_range?: string;
}
```

And a new request type:

```typescript
export interface UpdateWorkspaceRequest {
  name?: string;
  employee_range?: string;
}
```

---

## Frontend behaviour

- Admin opens Profile page → workspace name field and employee count dropdown become editable
- "Save Update" button activates when either field is dirty (differs from current value)
- On success: update `currentWorkspace` in context, show brief "Saved!" feedback
- On failure: show inline error

---

## Notes

- `slug` is NOT editable — we don't want broken invite links
- `logo_url` upload is a separate flow (avatar upload endpoint already exists for users — do we need one for workspace logo? If yes, spec separately)
- If `employee_range` isn't in the DB schema yet, a nullable `VARCHAR` column with no FK is fine
