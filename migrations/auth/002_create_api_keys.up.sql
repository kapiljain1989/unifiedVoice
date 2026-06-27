CREATE TABLE api_keys (
    key_id      VARCHAR(26) PRIMARY KEY,
    user_id     VARCHAR(26) NOT NULL REFERENCES users(user_id),
    org_id      VARCHAR(26) NOT NULL REFERENCES organizations(org_id),
    tenant_id   VARCHAR(64) NOT NULL,
    name        VARCHAR(100) NOT NULL,
    key_prefix  VARCHAR(8) NOT NULL,
    key_hash    VARCHAR(128) NOT NULL UNIQUE,
    scopes      TEXT[] DEFAULT '{}',
    last_used_at TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_api_keys_hash ON api_keys(key_hash) WHERE revoked_at IS NULL;
CREATE INDEX idx_api_keys_user ON api_keys(user_id);
CREATE INDEX idx_api_keys_org ON api_keys(org_id);
