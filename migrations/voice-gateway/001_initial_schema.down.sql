-- Drop all tables in reverse dependency order

-- Drop IVR Flows (referenced by did_routes)
DROP TABLE IF EXISTS ivr_flows CASCADE;

-- Drop DID Routes (references sip_trunks)
DROP TABLE IF EXISTS did_routes CASCADE;

-- Drop Webhooks and related tables
DROP TABLE IF EXISTS webhook_logs CASCADE;
DROP TABLE IF EXISTS webhooks CASCADE;

-- Drop Call Recordings
DROP TABLE IF EXISTS call_recordings CASCADE;

-- Drop SIP-related tables
DROP TABLE IF EXISTS sip_security_log CASCADE;
DROP TABLE IF EXISTS sip_trunk_acl CASCADE;
DROP TABLE IF EXISTS sip_trunks CASCADE;

-- Drop Queue-related tables
DROP TABLE IF EXISTS agent_queues CASCADE;
DROP TABLE IF EXISTS queues CASCADE;

-- Drop Queue Entries (references agents)
DROP TABLE IF EXISTS queue_entries CASCADE;

-- Drop Calls and related tables
DROP TABLE IF EXISTS call_transcripts CASCADE;
DROP TABLE IF EXISTS calls CASCADE;

-- Drop Agents
DROP TABLE IF EXISTS agents CASCADE;

-- Drop LLM and security config tables
DROP TABLE IF EXISTS llm_configs CASCADE;
DROP TABLE IF EXISTS voice_biometric_config CASCADE;
DROP TABLE IF EXISTS custom_robocall_keywords CASCADE;
DROP TABLE IF EXISTS custom_pii_patterns CASCADE;

-- Drop other tables
DROP TABLE IF EXISTS blocklist CASCADE;
DROP TABLE IF EXISTS voice_prints CASCADE;
DROP TABLE IF EXISTS documents CASCADE;
