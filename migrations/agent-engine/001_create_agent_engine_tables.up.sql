-- =============================================================
-- Database: unifiedvoice_agent_engine
-- Migration: 001_create_agent_engine_tables.up.sql
-- =============================================================

CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


-- =============================================================
-- Table: agents
-- =============================================================
CREATE TABLE IF NOT EXISTS agents (
    agent_id        VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    created_by      VARCHAR(26) NOT NULL,
    name            VARCHAR(200) NOT NULL,
    description     TEXT DEFAULT '',
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
    deployed_version INTEGER,
    endpoint_slug   VARCHAR(100),
    tags            TEXT[] DEFAULT '{}',
    settings        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agents_tenant ON agents(tenant_id);
CREATE INDEX idx_agents_tenant_status ON agents(tenant_id, status);
CREATE INDEX idx_agents_tenant_name ON agents(tenant_id, name);
CREATE UNIQUE INDEX idx_agents_tenant_slug ON agents(tenant_id, endpoint_slug)
    WHERE endpoint_slug IS NOT NULL;
CREATE INDEX idx_agents_created ON agents(created_at DESC);

CREATE TRIGGER trg_agents_updated_at
    BEFORE UPDATE ON agents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: agent_versions
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_versions (
    version_id      VARCHAR(26) PRIMARY KEY,
    agent_id        VARCHAR(26) NOT NULL REFERENCES agents(agent_id)
                        ON DELETE CASCADE,
    tenant_id       VARCHAR(64) NOT NULL,
    version         INTEGER NOT NULL,
    graph_data      JSONB NOT NULL,
    node_count      INTEGER NOT NULL DEFAULT 0,
    edge_count      INTEGER NOT NULL DEFAULT 0,
    is_valid        BOOLEAN NOT NULL DEFAULT false,
    validation_errors JSONB DEFAULT '[]',
    change_summary  TEXT DEFAULT '',
    created_by      VARCHAR(26) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_agent_versions_agent_version
    ON agent_versions(agent_id, version);
CREATE INDEX idx_agent_versions_tenant ON agent_versions(tenant_id);
CREATE INDEX idx_agent_versions_agent ON agent_versions(agent_id, created_at DESC);


-- =============================================================
-- Table: agent_sessions
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_sessions (
    session_id      VARCHAR(26) PRIMARY KEY,
    agent_id        VARCHAR(26) NOT NULL REFERENCES agents(agent_id),
    agent_version   INTEGER NOT NULL,
    tenant_id       VARCHAR(64) NOT NULL,
    user_id         VARCHAR(26),
    caller_identity VARCHAR(200),
    status          VARCHAR(20) NOT NULL DEFAULT 'connecting',
    end_reason      VARCHAR(30),
    turn_count      INTEGER NOT NULL DEFAULT 0,
    total_duration_ms BIGINT NOT NULL DEFAULT 0,
    stt_duration_ms  BIGINT NOT NULL DEFAULT 0,
    llm_tokens_used  INTEGER NOT NULL DEFAULT 0,
    tts_characters   INTEGER NOT NULL DEFAULT 0,
    tool_calls_count INTEGER NOT NULL DEFAULT 0,
    avg_turn_latency_ms INTEGER,
    client_info     JSONB DEFAULT '{}',
    error_message   TEXT,
    pod_id          VARCHAR(100),
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_tenant ON agent_sessions(tenant_id);
CREATE INDEX idx_sessions_agent ON agent_sessions(agent_id, started_at DESC);
CREATE INDEX idx_sessions_tenant_status ON agent_sessions(tenant_id, status);
CREATE INDEX idx_sessions_status ON agent_sessions(status)
    WHERE status IN ('connecting', 'active');
CREATE INDEX idx_sessions_started ON agent_sessions(started_at DESC);
CREATE INDEX idx_sessions_agent_version ON agent_sessions(agent_id, agent_version);

CREATE TRIGGER trg_sessions_updated_at
    BEFORE UPDATE ON agent_sessions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: agent_session_turns
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_session_turns (
    turn_id         VARCHAR(26) PRIMARY KEY,
    session_id      VARCHAR(26) NOT NULL REFERENCES agent_sessions(session_id)
                        ON DELETE CASCADE,
    tenant_id       VARCHAR(64) NOT NULL,
    turn_number     INTEGER NOT NULL,
    user_text       TEXT,
    agent_text      TEXT,
    was_interrupted BOOLEAN NOT NULL DEFAULT false,
    interrupted_at_char INTEGER,
    tool_calls      JSONB DEFAULT '[]',
    stt_latency_ms  INTEGER,
    llm_latency_ms  INTEGER,
    tts_latency_ms  INTEGER,
    total_latency_ms INTEGER,
    llm_tokens_in   INTEGER,
    llm_tokens_out  INTEGER,
    tts_characters  INTEGER,
    started_at      TIMESTAMPTZ NOT NULL,
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_turns_session ON agent_session_turns(session_id, turn_number);
CREATE INDEX idx_turns_tenant ON agent_session_turns(tenant_id);
CREATE INDEX idx_turns_started ON agent_session_turns(started_at DESC);


-- =============================================================
-- Table: agent_credentials
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_credentials (
    credential_id   VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    name            VARCHAR(200) NOT NULL,
    credential_type VARCHAR(30) NOT NULL,
    provider        VARCHAR(50) NOT NULL,
    encrypted_data  BYTEA NOT NULL,
    connection_config JSONB DEFAULT '{}',
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    last_verified_at TIMESTAMPTZ,
    created_by      VARCHAR(26) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_credentials_tenant ON agent_credentials(tenant_id);
CREATE INDEX idx_credentials_tenant_type ON agent_credentials(tenant_id, credential_type);
CREATE INDEX idx_credentials_tenant_provider ON agent_credentials(tenant_id, provider);

CREATE TRIGGER trg_credentials_updated_at
    BEFORE UPDATE ON agent_credentials
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: agent_templates
-- =============================================================
CREATE TABLE IF NOT EXISTS agent_templates (
    template_id     VARCHAR(26) PRIMARY KEY,
    name            VARCHAR(200) NOT NULL,
    description     TEXT DEFAULT '',
    category        VARCHAR(50) NOT NULL,
    graph_data      JSONB NOT NULL,
    thumbnail_url   TEXT,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_templates_active ON agent_templates(is_active, sort_order);
