# API Key Management — API Reference

> Service: Auth | Port: 8081 | Base path: `/v1/api-keys`

All endpoints require a valid Bearer JWT token in the `Authorization` header. Creating and revoking keys additionally require `api_key:manage` permission (Owner, Admin roles).

API keys provide an alternative authentication method for programmatic access. Once created, a key can be used via the `X-API-Key` header or `Authorization: ApiKey <key>` header on any authenticated endpoint.

---

## Endpoints

### POST /v1/api-keys

Create a new API key.

**Request Body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Human-readable name for the key |

```json
{
  "name": "CI Pipeline"
}
```

**Response** `201 Created`

```json
{
  "data": {
    "key_id": "key_8f3a1b2c-...",
    "name": "CI Pipeline",
    "key_prefix": "a1b2c3d4",
    "key": "uv_k_a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0...",
    "created_at": "2026-06-28T10:00:00Z"
  },
  "meta": { "request_id": "req_...", "timestamp": "2026-06-28T10:00:00Z" }
}
```

> **Important:** The full `key` value is returned only at creation time. Store it securely — it cannot be retrieved again.

**Key format:** Keys are prefixed with `uv_k_` followed by a random string. The first 8 characters after the prefix are stored as `key_prefix` for identification. The full key is SHA-256 hashed before storage.

---

### GET /v1/api-keys

List all API keys for the authenticated user.

**Response** `200 OK`

```json
{
  "data": {
    "api_keys": [
      {
        "key_id": "key_8f3a1b2c-...",
        "name": "CI Pipeline",
        "key_prefix": "a1b2c3d4",
        "last_used_at": "2026-06-28T12:00:00Z",
        "expires_at": null,
        "revoked_at": null,
        "created_at": "2026-06-28T10:00:00Z"
      }
    ]
  }
}
```

> The raw key value is never returned in list responses.

---

### DELETE /v1/api-keys/:key_id

Revoke an API key. The key remains in the list with a `revoked_at` timestamp but can no longer be used for authentication.

**Response** `200 OK`

```json
{
  "data": { "revoked": true },
  "meta": { "request_id": "req_...", "timestamp": "2026-06-28T10:00:00Z" }
}
```

---

## Authentication with API Keys

API keys can be used as an alternative to JWT Bearer tokens on any authenticated endpoint.

### Header Formats

| Header | Format | Example |
|--------|--------|---------|
| `X-API-Key` | Raw key | `X-API-Key: uv_k_a1b2c3d4...` |
| `Authorization` | `ApiKey` scheme | `Authorization: ApiKey uv_k_a1b2c3d4...` |

### Behavior

- The API key is resolved to the user who created it
- The user's org membership and RBAC role are loaded, providing the same permission context as a JWT
- Revoked keys return `401 Unauthorized`
- `last_used_at` is updated on each successful authentication

---

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `UNAUTHORIZED` | 401 | Missing or invalid authentication |
| `FORBIDDEN` | 403 | User lacks `api_key:manage` permission |
| `NOT_FOUND` | 404 | Key ID does not exist |
| `INVALID_INPUT` | 400 | Missing required `name` field |

---

## E2E Tests

| Test | Description |
|------|-------------|
| `TestAPIKeyCreate` | Create key, verify key_id, name, raw key returned |
| `TestAPIKeyList` | Create 2 keys, list, verify raw key not in response |
| `TestAPIKeyRevoke` | Create key, revoke, verify revoked_at set in list |
| `TestAPIKeyAuth` | Create key, use X-API-Key header on /v1/users/me |
| `TestAPIKeyAuthRevoked` | Revoke key, verify 401 on subsequent use |
| `TestAPIKeyAuthApiKeyHeader` | Use Authorization: ApiKey header format |
| `TestAPIKeyCreateNoAuth` | Create without auth, verify 401 |
