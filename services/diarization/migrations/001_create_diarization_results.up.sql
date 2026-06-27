CREATE TABLE IF NOT EXISTS diarization_results (
    job_id VARCHAR(26) PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    speaker_count INTEGER NOT NULL DEFAULT 0,
    segments JSONB NOT NULL DEFAULT '[]',
    processing_ms BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_diarization_tenant ON diarization_results(tenant_id);
