-- Voice Gateway Production Schema v1
-- Consolidated from migrations 001, 003-010 (skipping seed data)
-- Multi-tenant calling platform with SIP, DID routing, recording, and webhooks

CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Agents (call center agents)
CREATE TABLE agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name TEXT NOT NULL,
    email TEXT,
    phone TEXT,
    extension TEXT,
    department TEXT DEFAULT 'Support',
    expertise TEXT[] DEFAULT '{}',
    status TEXT DEFAULT 'Available',
    max_calls INT DEFAULT 3,
    active_calls INT DEFAULT 0,
    languages TEXT[] DEFAULT '{English}',
    priority INT DEFAULT 1,
    schedule JSONB,
    customer_tiers TEXT[] DEFAULT '{standard}',
    current_calls INT DEFAULT 0,
    last_call_end TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_agents_tenant ON agents(tenant_id);
CREATE INDEX idx_agents_email ON agents(email);

-- Calls (complete call history)
CREATE TABLE calls (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    caller_number TEXT,
    called_number TEXT,
    agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    mode TEXT NOT NULL DEFAULT 'interactive',
    status TEXT DEFAULT 'active',
    start_time TIMESTAMPTZ DEFAULT NOW(),
    end_time TIMESTAMPTZ,
    duration INT DEFAULT 0,
    summary TEXT,
    sentiment TEXT DEFAULT 'neutral',
    action_items TEXT[] DEFAULT '{}',
    commitments TEXT[] DEFAULT '{}',
    transcript JSONB DEFAULT '[]',
    suggestions JSONB DEFAULT '[]',
    voice_sentiment JSONB,
    robocall_score FLOAT DEFAULT 0,
    robocall_category TEXT DEFAULT 'human',
    pii_detected BOOLEAN DEFAULT FALSE,
    llm_model TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_calls_tenant ON calls(tenant_id);
CREATE INDEX idx_calls_agent ON calls(agent_id);
CREATE INDEX idx_calls_start ON calls(start_time DESC);
CREATE INDEX idx_calls_status ON calls(status);

-- Call transcripts (per-utterance for search and history)
CREATE TABLE call_transcripts (
    id BIGSERIAL PRIMARY KEY,
    call_id UUID REFERENCES calls(id) ON DELETE CASCADE,
    speaker TEXT NOT NULL,
    text TEXT NOT NULL,
    timestamp TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_transcript_call ON call_transcripts(call_id);

-- Documents (RAG knowledge base metadata)
CREATE TABLE documents (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    category TEXT,
    content TEXT,
    chroma_id TEXT,
    chunks INT DEFAULT 0,
    status TEXT DEFAULT 'indexed',
    uploaded_at TIMESTAMPTZ DEFAULT NOW()
);

-- SIP Trunks
CREATE TABLE sip_trunks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name TEXT NOT NULL,
    provider TEXT DEFAULT 'custom',
    address TEXT NOT NULL,
    port INT DEFAULT 5060,
    transport TEXT DEFAULT 'udp',
    register BOOLEAN DEFAULT FALSE,
    username TEXT,
    password TEXT,
    caller_id TEXT,
    codecs TEXT DEFAULT 'PCMU,PCMA,G722',
    status TEXT DEFAULT 'active',
    trunk_type TEXT DEFAULT 'direct',
    auth_realm TEXT DEFAULT '',
    auth_user TEXT DEFAULT '',
    auth_password_hash TEXT DEFAULT '',
    tls_enabled BOOLEAN DEFAULT FALSE,
    srtp_enabled BOOLEAN DEFAULT FALSE,
    security_policy TEXT DEFAULT 'strict',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_sip_trunks_tenant ON sip_trunks(tenant_id);

-- Voice Prints (biometrics)
CREATE TABLE voice_prints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    label TEXT NOT NULL,
    type TEXT NOT NULL,
    features JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Blocklist (robocall)
CREATE TABLE blocklist (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number TEXT UNIQUE NOT NULL,
    reason TEXT,
    source TEXT DEFAULT 'manual',
    call_count INT DEFAULT 1,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- LLM Configs
CREATE TABLE llm_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    region TEXT,
    is_default BOOLEAN DEFAULT FALSE,
    system_prompt TEXT,
    max_tokens INT DEFAULT 512,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Queue entries (persisted across restarts)
CREATE TABLE queue_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    call_id TEXT NOT NULL,
    caller_number TEXT,
    queue_name TEXT NOT NULL DEFAULT 'Support',
    reason TEXT,
    priority TEXT DEFAULT 'normal',
    wait_start TIMESTAMPTZ DEFAULT NOW(),
    assigned_agent UUID REFERENCES agents(id) ON DELETE SET NULL,
    status TEXT DEFAULT 'waiting',
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_queue_entries_status ON queue_entries(status, queue_name);

-- Custom security rules
CREATE TABLE custom_pii_patterns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,
    regex TEXT NOT NULL,
    mask TEXT NOT NULL DEFAULT '[REDACTED]',
    level TEXT NOT NULL DEFAULT 'high',
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE custom_robocall_keywords (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phrase TEXT UNIQUE NOT NULL,
    weight FLOAT DEFAULT 1.0,
    category TEXT DEFAULT 'spam',
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Voice biometric configuration
CREATE TABLE voice_biometric_config (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key TEXT UNIQUE NOT NULL,
    value TEXT NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Queue definitions
CREATE TABLE queues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    skills_required TEXT[] DEFAULT '{}',
    max_wait_seconds INT DEFAULT 300,
    overflow_queue TEXT,
    routing_strategy TEXT DEFAULT 'skills',
    wrap_up_sec INT DEFAULT 15,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Agent-queue membership (many-to-many)
CREATE TABLE agent_queues (
    agent_id UUID REFERENCES agents(id) ON DELETE CASCADE,
    queue_id UUID REFERENCES queues(id) ON DELETE CASCADE,
    PRIMARY KEY (agent_id, queue_id)
);

-- SIP Trunk ACL (IP whitelist)
CREATE TABLE sip_trunk_acl (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trunk_id UUID REFERENCES sip_trunks(id) ON DELETE CASCADE,
    ip_address TEXT NOT NULL,
    cidr_bits INT DEFAULT 32,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_trunk_acl_trunk ON sip_trunk_acl(trunk_id);
CREATE INDEX idx_trunk_acl_ip ON sip_trunk_acl(ip_address);

-- SIP security audit log
CREATE TABLE sip_security_log (
    id BIGSERIAL PRIMARY KEY,
    event_type TEXT NOT NULL,
    trunk_id UUID REFERENCES sip_trunks(id) ON DELETE SET NULL,
    trunk_name TEXT,
    source_ip TEXT,
    call_id TEXT,
    details TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_security_log_time ON sip_security_log(created_at DESC);
CREATE INDEX idx_security_log_type ON sip_security_log(event_type);

-- DID routing table
CREATE TABLE did_routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    did_pattern TEXT NOT NULL,
    match_type TEXT DEFAULT 'exact',
    trunk_id UUID REFERENCES sip_trunks(id) ON DELETE SET NULL,
    destination_type TEXT NOT NULL,
    destination_value TEXT NOT NULL,
    priority INT DEFAULT 0,
    time_condition JSONB,
    overflow_destination TEXT,
    ivr_id UUID,
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_did_routes_tenant ON did_routes(tenant_id);
CREATE INDEX idx_did_routes_pattern ON did_routes(did_pattern);
CREATE INDEX idx_did_routes_priority ON did_routes(priority DESC);

-- Call recordings
CREATE TABLE call_recordings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    call_id TEXT NOT NULL,
    file_path TEXT NOT NULL,
    format TEXT DEFAULT 'wav',
    sample_rate INT DEFAULT 16000,
    channels INT DEFAULT 2,
    duration_sec INT,
    file_size_bytes BIGINT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_call_recordings_tenant ON call_recordings(tenant_id);
CREATE INDEX idx_recording_call_id ON call_recordings(call_id);

-- Webhooks
CREATE TABLE webhooks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    method TEXT DEFAULT 'POST',
    headers JSONB DEFAULT '{}',
    auth_type TEXT DEFAULT 'none',
    auth_value TEXT,
    events TEXT[] DEFAULT '{}',
    enabled BOOLEAN DEFAULT TRUE,
    retry_count INT DEFAULT 3,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_webhooks_tenant ON webhooks(tenant_id);

-- Webhook logs
CREATE TABLE webhook_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id UUID REFERENCES webhooks(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    call_id TEXT,
    status_code INT,
    response_body TEXT,
    error TEXT,
    sent_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_webhook_logs_webhook ON webhook_logs(webhook_id);
CREATE INDEX idx_webhook_logs_sent ON webhook_logs(sent_at);

-- IVR Flows
CREATE TABLE ivr_flows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    flow_data JSONB NOT NULL DEFAULT '{}',
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_ivr_flows_tenant ON ivr_flows(tenant_id);

-- Add FK constraint for ivr_id in did_routes
ALTER TABLE did_routes ADD CONSTRAINT fk_did_routes_ivr
    FOREIGN KEY (ivr_id) REFERENCES ivr_flows(id) ON DELETE SET NULL;

-- Apply update_updated_at trigger to tables with updated_at columns
CREATE TRIGGER trigger_agents_updated_at BEFORE UPDATE ON agents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trigger_sip_trunks_updated_at BEFORE UPDATE ON sip_trunks
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trigger_ivr_flows_updated_at BEFORE UPDATE ON ivr_flows
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trigger_voice_biometric_config_updated_at BEFORE UPDATE ON voice_biometric_config
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
