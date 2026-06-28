# Org Member Management — API Reference

> Service: Auth | Port: 8081 | Base path: `/v1/members`

All endpoints require a valid Bearer JWT token (or API key) in the `Authorization` header. The authenticated user's org is used automatically — no org_id parameter needed. Write operations require RBAC permissions: `org:invite` for inviting and `org:manage` for role changes and removal (Owner and Admin roles).

---

## Endpoints

### POST /v1/members

Invite an existing user to the authenticated user's organization by email. The target user must already have a UnifiedVoice account. Assignable roles are `admin`, `member`, or `viewer` — `owner` cannot be assigned via invite.

**Permission:** `org:invite`

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | Email of the user to invite |
| `role` | string | Yes | Role to assign: `admin`, `member`, or `viewer` |

```json
{
  "email": "colleague@company.com",
  "role": "member"
}
```

**Response** `201 Created`

```json
{
  "data": {
    "user_id": "usr_3f80b3ad-...",
    "email": "colleague@company.com",
    "full_name": "Jane Doe",
    "role": "member",
    "joined_at": "2026-06-28T10:00:00Z"
  },
  "meta": { "request_id": "req_...", "timestamp": "2026-06-28T10:00:00Z" }
}
```

---

### GET /v1/members

List all members of the authenticated user's organization. Returns user details (email, name) joined with membership info (role, join date).

**Response** `200 OK`

```json
{
  "data": {
    "members": [
      {
        "user_id": "usr_2f80b3ad-...",
        "email": "owner@company.com",
        "full_name": "John Owner",
        "role": "owner",
        "joined_at": "2026-06-01T08:00:00Z"
      },
      {
        "user_id": "usr_3f80b3ad-...",
        "email": "colleague@company.com",
        "full_name": "Jane Doe",
        "role": "member",
        "joined_at": "2026-06-28T10:00:00Z"
      }
    ]
  }
}
```

---

### PUT /v1/members/:user_id/role

Update a member's role within the organization. Valid roles: `owner`, `admin`, `member`, `viewer`. Cannot demote the last owner — at least one owner must remain.

**Permission:** `org:manage`

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `role` | string | Yes | New role: `owner`, `admin`, `member`, or `viewer` |

```json
{
  "role": "admin"
}
```

**Response** `200 OK`

```json
{
  "data": { "updated": true },
  "meta": { "request_id": "req_...", "timestamp": "2026-06-28T10:00:00Z" }
}
```

---

### DELETE /v1/members/:user_id

Remove a member from the organization. Cannot remove the last owner.

**Permission:** `org:manage`

**Response** `200 OK`

```json
{
  "data": { "removed": true },
  "meta": { "request_id": "req_...", "timestamp": "2026-06-28T10:00:00Z" }
}
```

---

## RBAC Roles & Permissions

| Role | `org:invite` | `org:manage` | Can be invited | Notes |
|------|:---:|:---:|:---:|-------|
| Owner | Yes | Yes | No | Created at registration; at least one must exist |
| Admin | Yes | Yes | Yes | Can invite and manage members |
| Member | No | No | Yes | Standard access |
| Viewer | No | No | Yes | Read-only access |

---

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `UNAUTHORIZED` | 401 | Missing or invalid authentication |
| `FORBIDDEN` | 403 | User lacks required permission |
| `NOT_FOUND` | 404 | User email or member not found |
| `CONFLICT` | 409 | User is already a member of the organization |
| `INVALID_INPUT` | 400 | Invalid role, missing fields, or last-owner violation |

---

## E2E Tests

| Test | Description |
|------|-------------|
| `TestMemberList` | Register user, verify owner appears in member list |
| `TestMemberInvite` | Register two users, invite second, verify list shows both |
| `TestMemberUpdateRole` | Invite member, change role to admin, verify change persists |
| `TestMemberRemove` | Invite member, remove, verify no longer in list |
| `TestMemberInviteNoAuth` | Invite without auth, verify 401 |
| `TestMemberCannotRemoveLastOwner` | Attempt to remove sole owner, verify INVALID_INPUT error |
