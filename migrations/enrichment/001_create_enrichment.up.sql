CREATE TABLE IF NOT EXISTS enrichment_results (
    job_id        VARCHAR(64) PRIMARY KEY,
    tenant_id     VARCHAR(64) NOT NULL,
    summary       TEXT NOT NULL DEFAULT '',
    entities      JSONB NOT NULL DEFAULT '[]',
    action_items  JSONB NOT NULL DEFAULT '[]',
    sentiment     VARCHAR(20) NOT NULL DEFAULT '',
    provider      VARCHAR(50) NOT NULL,
    model         VARCHAR(100) NOT NULL,
    processing_ms BIGINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_enrichment_tenant ON enrichment_results(tenant_id, created_at DESC);
