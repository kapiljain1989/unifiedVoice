CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS pipeline_events (
    event_id         VARCHAR(64) NOT NULL,
    job_id           VARCHAR(64) NOT NULL,
    tenant_id        VARCHAR(64) NOT NULL,
    status           VARCHAR(20) NOT NULL,
    pipeline_type    VARCHAR(30) NOT NULL DEFAULT 'standard',
    total_duration_ms BIGINT NOT NULL DEFAULT 0,
    step_count       INT NOT NULL DEFAULT 0,
    error_message    TEXT DEFAULT '',
    steps_json       JSONB DEFAULT '[]',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY RANGE (created_at);

CREATE TABLE pipeline_events_default PARTITION OF pipeline_events DEFAULT;

CREATE INDEX idx_pipeline_events_tenant ON pipeline_events(tenant_id);
CREATE INDEX idx_pipeline_events_tenant_status ON pipeline_events(tenant_id, status, created_at);
CREATE INDEX idx_pipeline_events_job ON pipeline_events(job_id);

CREATE TABLE IF NOT EXISTS daily_pipeline_stats (
    tenant_id       VARCHAR(64) NOT NULL,
    day             DATE NOT NULL,
    pipeline_type   VARCHAR(30) NOT NULL DEFAULT 'standard',
    total_jobs      BIGINT NOT NULL DEFAULT 0,
    completed_jobs  BIGINT NOT NULL DEFAULT 0,
    failed_jobs     BIGINT NOT NULL DEFAULT 0,
    cancelled_jobs  BIGINT NOT NULL DEFAULT 0,
    total_duration_ms BIGINT NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, day, pipeline_type)
);

CREATE TRIGGER trg_daily_pipeline_stats_updated_at
    BEFORE UPDATE ON daily_pipeline_stats
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE IF NOT EXISTS daily_step_stats (
    tenant_id       VARCHAR(64) NOT NULL,
    day             DATE NOT NULL,
    step_name       VARCHAR(30) NOT NULL,
    total_runs      BIGINT NOT NULL DEFAULT 0,
    completed_runs  BIGINT NOT NULL DEFAULT 0,
    failed_runs     BIGINT NOT NULL DEFAULT 0,
    skipped_runs    BIGINT NOT NULL DEFAULT 0,
    total_duration_ms BIGINT NOT NULL DEFAULT 0,
    min_duration_ms BIGINT NOT NULL DEFAULT 0,
    max_duration_ms BIGINT NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, day, step_name)
);

CREATE TRIGGER trg_daily_step_stats_updated_at
    BEFORE UPDATE ON daily_step_stats
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
