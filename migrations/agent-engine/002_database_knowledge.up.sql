-- =============================================================
-- Database: unifiedvoice_agent_engine
-- Migration: 002_database_knowledge.up.sql
-- =============================================================

-- =============================================================
-- Table: database_queries (saved/predefined queries)
-- =============================================================
CREATE TABLE IF NOT EXISTS database_queries (
    id              VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    credential_id   VARCHAR(26) NOT NULL REFERENCES agent_credentials(credential_id),
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    sql_template    TEXT NOT NULL,
    parameters      JSONB DEFAULT '[]',
    created_by      VARCHAR(64) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_db_queries_tenant ON database_queries(tenant_id);
CREATE INDEX idx_db_queries_credential ON database_queries(credential_id);

CREATE TRIGGER trg_db_queries_updated_at
    BEFORE UPDATE ON database_queries
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();


-- =============================================================
-- Table: query_history
-- =============================================================
CREATE TABLE IF NOT EXISTS query_history (
    id              VARCHAR(26) PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    credential_id   VARCHAR(26) NOT NULL REFERENCES agent_credentials(credential_id),
    user_id         VARCHAR(64) NOT NULL,
    natural_query   TEXT,
    generated_sql   TEXT NOT NULL,
    row_count       INT DEFAULT 0,
    execution_ms    INT DEFAULT 0,
    status          VARCHAR(20) NOT NULL DEFAULT 'success',
    error_message   TEXT,
    source          VARCHAR(20) NOT NULL DEFAULT 'manual',
    saved_query_id  VARCHAR(26) REFERENCES database_queries(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_query_history_tenant ON query_history(tenant_id);
CREATE INDEX idx_query_history_credential ON query_history(credential_id);
CREATE INDEX idx_query_history_source ON query_history(source);
CREATE INDEX idx_query_history_created ON query_history(created_at DESC);


-- =============================================================
-- Table: query_feedback
-- =============================================================
CREATE TABLE IF NOT EXISTS query_feedback (
    id               VARCHAR(26) PRIMARY KEY,
    query_history_id VARCHAR(26) NOT NULL REFERENCES query_history(id) ON DELETE CASCADE,
    tenant_id        VARCHAR(64) NOT NULL,
    user_id          VARCHAR(64) NOT NULL,
    rating           VARCHAR(10) NOT NULL,
    comment          TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(query_history_id)
);

CREATE INDEX idx_query_feedback_tenant ON query_feedback(tenant_id);
CREATE INDEX idx_query_feedback_rating ON query_feedback(rating);
