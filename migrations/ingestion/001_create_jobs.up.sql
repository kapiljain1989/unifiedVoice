CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS jobs (
    id               VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    user_id          VARCHAR(26) NOT NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'queued',
    file_name        TEXT NOT NULL,
    file_path        TEXT NOT NULL,
    file_size_bytes  BIGINT NOT NULL,
    duration_ms      BIGINT,
    codec            VARCHAR(20),
    sample_rate      INTEGER,
    channels         SMALLINT,
    language         VARCHAR(10) DEFAULT 'auto',
    pipeline         VARCHAR(20) NOT NULL DEFAULT 'standard',
    priority         VARCHAR(20) NOT NULL DEFAULT 'normal',
    provider         VARCHAR(20) DEFAULT 'auto',
    pipeline_config  JSONB NOT NULL DEFAULT '{}',
    callback_url     TEXT,
    custom_metadata  JSONB DEFAULT '{}',
    error_message    TEXT,
    transcript_id    VARCHAR(26),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_jobs_tenant_id ON jobs(tenant_id);
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_tenant_status ON jobs(tenant_id, status);
CREATE INDEX idx_jobs_created_at ON jobs(created_at DESC);
CREATE INDEX idx_jobs_priority_status ON jobs(priority, status) WHERE status = 'queued';

CREATE TRIGGER trg_jobs_updated_at
    BEFORE UPDATE ON jobs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
