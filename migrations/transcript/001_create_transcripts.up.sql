CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS transcripts (
    id               VARCHAR(36) PRIMARY KEY,
    job_id           VARCHAR(26) NOT NULL,
    tenant_id        VARCHAR(64) NOT NULL,
    language         VARCHAR(10) NOT NULL DEFAULT 'en',
    full_text        TEXT NOT NULL DEFAULT '',
    segments         JSONB NOT NULL DEFAULT '[]',
    provider         VARCHAR(30),
    model            VARCHAR(50),
    audio_duration_ms BIGINT NOT NULL DEFAULT 0,
    word_count       INTEGER NOT NULL DEFAULT 0,
    confidence       DOUBLE PRECISION NOT NULL DEFAULT 0,
    status           VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transcripts_tenant ON transcripts(tenant_id);
CREATE INDEX idx_transcripts_job ON transcripts(job_id);
CREATE INDEX idx_transcripts_tenant_status ON transcripts(tenant_id, status);
CREATE INDEX idx_transcripts_created ON transcripts(created_at DESC);

CREATE TRIGGER trg_transcripts_updated_at
    BEFORE UPDATE ON transcripts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
