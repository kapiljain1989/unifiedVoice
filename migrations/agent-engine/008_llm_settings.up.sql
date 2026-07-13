-- Add scope to credentials: 'platform' (super_admin managed, shared) or 'tenant' (owner managed, private)
ALTER TABLE agent_credentials ADD COLUMN IF NOT EXISTS scope VARCHAR(20) NOT NULL DEFAULT 'tenant';
CREATE INDEX IF NOT EXISTS idx_credentials_scope ON agent_credentials(scope);

-- Tenant LLM settings: maps purpose → credential
CREATE TABLE IF NOT EXISTS tenant_settings (
    tenant_id       VARCHAR(64) NOT NULL,
    purpose         VARCHAR(50) NOT NULL,
    credential_id   VARCHAR(26) NOT NULL REFERENCES agent_credentials(credential_id) ON DELETE CASCADE,
    model           VARCHAR(100) NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, purpose)
);

CREATE TRIGGER trg_tenant_settings_updated_at
    BEFORE UPDATE ON tenant_settings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

-- LLM usage tracking (always recorded; platform usage = billable, BYOK = stats only)
CREATE TABLE IF NOT EXISTS llm_usage (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id         VARCHAR(64) NOT NULL,
    credential_id     VARCHAR(26) NOT NULL,
    scope             VARCHAR(20) NOT NULL,
    purpose           VARCHAR(50) NOT NULL,
    provider          VARCHAR(50) NOT NULL,
    model             VARCHAR(100) NOT NULL,
    prompt_tokens     INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens      INTEGER NOT NULL DEFAULT 0,
    latency_ms        INTEGER NOT NULL DEFAULT 0,
    status            VARCHAR(20) NOT NULL DEFAULT 'success',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_llm_usage_tenant_time ON llm_usage(tenant_id, created_at DESC);
CREATE INDEX idx_llm_usage_billing ON llm_usage(scope, tenant_id, created_at) WHERE scope = 'platform';
