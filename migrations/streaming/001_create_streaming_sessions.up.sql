CREATE TABLE IF NOT EXISTS streaming_sessions (
    session_id VARCHAR(26) PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(26) NOT NULL,
    language VARCHAR(10) NOT NULL DEFAULT 'en',
    provider VARCHAR(30) NOT NULL,
    model VARCHAR(50) NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    duration_ms BIGINT NOT NULL DEFAULT 0,
    word_count INTEGER NOT NULL DEFAULT 0,
    segment_count INTEGER NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_streaming_tenant ON streaming_sessions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_streaming_user ON streaming_sessions(user_id, started_at DESC);
