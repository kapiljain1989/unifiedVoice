CREATE TABLE sip_routes (
    id              VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    credential_id   VARCHAR(26) NOT NULL REFERENCES agent_credentials(credential_id),
    agent_id        VARCHAR(26) NOT NULL REFERENCES agents(agent_id),
    phone_number    VARCHAR(20) NOT NULL,
    description     TEXT,
    active          BOOLEAN NOT NULL DEFAULT true,
    max_concurrent  INT DEFAULT 10,
    created_by      VARCHAR(64) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(phone_number)
);
CREATE INDEX idx_sip_routes_tenant ON sip_routes(tenant_id);
CREATE INDEX idx_sip_routes_phone ON sip_routes(phone_number);
CREATE INDEX idx_sip_routes_agent ON sip_routes(agent_id);
CREATE TRIGGER update_sip_routes_updated_at BEFORE UPDATE ON sip_routes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TABLE call_recordings (
    id              VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    call_sid        VARCHAR(64) NOT NULL,
    agent_id        VARCHAR(26),
    source          VARCHAR(20) NOT NULL DEFAULT 'provider',
    caller_uri      TEXT,
    callee_uri      TEXT,
    recording_url   TEXT,
    duration_s      INT DEFAULT 0,
    storage_path    TEXT,
    channels        INT DEFAULT 1,
    sample_rate     INT DEFAULT 8000,
    metadata        JSONB DEFAULT '{}',
    status          VARCHAR(20) NOT NULL DEFAULT 'recording',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);
CREATE INDEX idx_call_recordings_tenant ON call_recordings(tenant_id);
CREATE INDEX idx_call_recordings_call ON call_recordings(call_sid);
CREATE INDEX idx_call_recordings_source ON call_recordings(source);
CREATE INDEX idx_call_recordings_status ON call_recordings(status);
