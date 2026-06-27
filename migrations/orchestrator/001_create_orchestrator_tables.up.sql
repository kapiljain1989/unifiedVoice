CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS job_pipelines (
    job_id           VARCHAR(26) PRIMARY KEY,
    tenant_id        VARCHAR(64) NOT NULL,
    status           VARCHAR(20) NOT NULL DEFAULT 'pending',
    steps            JSONB NOT NULL DEFAULT '[]',
    current_step     VARCHAR(30),
    priority         VARCHAR(20) NOT NULL DEFAULT 'normal',
    retry_count      INTEGER NOT NULL DEFAULT 0,
    max_retries      INTEGER NOT NULL DEFAULT 3,
    agent_decision   JSONB,
    dispatch_params  JSONB NOT NULL DEFAULT '{}',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_pipelines_tenant ON job_pipelines(tenant_id);
CREATE INDEX IF NOT EXISTS idx_pipelines_status ON job_pipelines(status);
CREATE INDEX IF NOT EXISTS idx_pipelines_tenant_status ON job_pipelines(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_pipelines_priority ON job_pipelines(priority, status) WHERE status IN ('pending', 'processing');
CREATE INDEX IF NOT EXISTS idx_pipelines_created ON job_pipelines(created_at DESC);

CREATE TRIGGER trg_pipelines_updated_at
    BEFORE UPDATE ON job_pipelines
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE IF NOT EXISTS job_step_log (
    id               BIGSERIAL PRIMARY KEY,
    job_id           VARCHAR(26) NOT NULL,
    step             VARCHAR(30) NOT NULL,
    status           VARCHAR(20) NOT NULL,
    attempt          INTEGER NOT NULL DEFAULT 1,
    provider         VARCHAR(30),
    model            VARCHAR(50),
    error_message    TEXT,
    duration_ms      BIGINT,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_step_log_job ON job_step_log(job_id);
CREATE INDEX IF NOT EXISTS idx_step_log_step ON job_step_log(job_id, step, attempt);
