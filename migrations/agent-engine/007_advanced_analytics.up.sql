CREATE TABLE IF NOT EXISTS session_feedback (
    feedback_id  VARCHAR(26) PRIMARY KEY,
    session_id   VARCHAR(26) NOT NULL REFERENCES agent_sessions(session_id) ON DELETE CASCADE,
    agent_id     VARCHAR(26) NOT NULL,
    tenant_id    VARCHAR(64) NOT NULL,
    rating       SMALLINT NOT NULL CHECK (rating >= 1 AND rating <= 5),
    source       VARCHAR(20) NOT NULL DEFAULT 'dtmf',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_session_feedback_agent ON session_feedback(agent_id, created_at DESC);
CREATE INDEX idx_session_feedback_tenant ON session_feedback(tenant_id);
CREATE UNIQUE INDEX idx_session_feedback_session ON session_feedback(session_id);
