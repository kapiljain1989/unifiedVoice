CREATE TABLE IF NOT EXISTS translations (
    translation_id VARCHAR(26) PRIMARY KEY,
    job_id VARCHAR(26) NOT NULL,
    tenant_id VARCHAR(64) NOT NULL,
    source_lang VARCHAR(10) NOT NULL,
    target_lang VARCHAR(10) NOT NULL,
    provider VARCHAR(30) NOT NULL,
    segment_count INTEGER NOT NULL DEFAULT 0,
    segments JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_translations_job ON translations(job_id);
CREATE INDEX IF NOT EXISTS idx_translations_tenant ON translations(tenant_id);
