# Workspace Update — Backend Implementation

## Endpoint

`PATCH /api/v1/workspaces/:id`

**Auth:** JWT required (`Protected`). FGA `admin` relation on workspace required — returns `403` if caller is not admin.

---

## Request body

```json
{
  "name": "Acme Corp",
  "employee_range": "10 - 50"
}
```

Both fields are optional — only send what changed. Returns `400` if:
- Neither field is provided
- `employee_range` is not one of: `"1 - 10"`, `"10 - 50"`, `"50 - 100"`, `"100 - 500"`, `"500+"`

---

## Response 200

```json
{
  "status": "success",
  "successfully": true,
  "message": "Workspace updated successfully",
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

---

## TypeScript changes needed

Add `employee_range` to the existing workspace type:

```typescript
export interface WorkspaceResponse {
  // existing fields
  employee_range?: string;
}

export interface UpdateWorkspaceRequest {
  name?: string;
  employee_range?: string;
}
```

Service call:

```typescript
// services/workspace.ts
export const updateWorkspace = (workspaceId: string, data: UpdateWorkspaceRequest) =>
  api.patch<Response<WorkspaceResponse>>(`/workspaces/${workspaceId}`, data);
```

---

## Cache invalidation

On success, cache keys `WS:DETAIL:{id}` and `WS:LIST:{user_id}` are invalidated automatically.

---

## Migration applied

`employee_range VARCHAR(20)` column added to `workspaces` table (migration `016`).

---

## Notes

- `slug` is NOT editable via this endpoint — slug changes would break invite links
- `logo_url` is a separate flow — spec separately if needed
- The `GetWorkspace` response now also includes `employee_range` in the detail view
