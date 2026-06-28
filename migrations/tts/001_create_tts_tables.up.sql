CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS tts_requests (
    id          VARCHAR(26) PRIMARY KEY,
    tenant_id   VARCHAR(64) NOT NULL,
    user_id     VARCHAR(26) NOT NULL,
    job_id      VARCHAR(64),
    text        TEXT NOT NULL,
    voice_id    VARCHAR(64) NOT NULL DEFAULT 'alloy',
    language    VARCHAR(10) NOT NULL DEFAULT 'en',
    format      VARCHAR(10) NOT NULL DEFAULT 'mp3',
    provider    VARCHAR(30) NOT NULL DEFAULT 'stub',
    model       VARCHAR(64) NOT NULL DEFAULT '',
    status      VARCHAR(20) NOT NULL DEFAULT 'queued',
    duration_ms BIGINT,
    characters  INTEGER NOT NULL DEFAULT 0,
    file_path   TEXT,
    audio_url   TEXT,
    error_message TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tts_requests_tenant ON tts_requests(tenant_id);
CREATE INDEX idx_tts_requests_tenant_status ON tts_requests(tenant_id, status);
CREATE INDEX idx_tts_requests_user ON tts_requests(tenant_id, user_id);
CREATE INDEX idx_tts_requests_job ON tts_requests(job_id) WHERE job_id IS NOT NULL;
CREATE INDEX idx_tts_requests_created_at ON tts_requests(created_at DESC);

CREATE TRIGGER trg_tts_requests_updated_at
    BEFORE UPDATE ON tts_requests
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE IF NOT EXISTS voices (
    id          VARCHAR(26) PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    language    VARCHAR(10) NOT NULL DEFAULT 'en',
    gender      VARCHAR(10) NOT NULL DEFAULT 'neutral',
    provider    VARCHAR(30) NOT NULL,
    model       VARCHAR(64) NOT NULL DEFAULT '',
    is_default  BOOLEAN NOT NULL DEFAULT false,
    sample_url  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_voices_provider ON voices(provider);
CREATE INDEX idx_voices_language ON voices(language);

INSERT INTO voices (id, name, language, gender, provider, model, is_default) VALUES
    ('01VOICE_ALLOY00000', 'Alloy', 'en', 'neutral', 'openai', 'tts-1', true),
    ('01VOICE_ECHO000000', 'Echo', 'en', 'male', 'openai', 'tts-1', false),
    ('01VOICE_FABLE00000', 'Fable', 'en', 'female', 'openai', 'tts-1', false),
    ('01VOICE_ONYX000000', 'Onyx', 'en', 'male', 'openai', 'tts-1', false),
    ('01VOICE_NOVA000000', 'Nova', 'en', 'female', 'openai', 'tts-1', false),
    ('01VOICE_SHIMMER000', 'Shimmer', 'en', 'female', 'openai', 'tts-1', false),
    ('01VOICE_STUB000000', 'Stub Voice', 'en', 'neutral', 'stub', '', true)
ON CONFLICT (id) DO NOTHING;
