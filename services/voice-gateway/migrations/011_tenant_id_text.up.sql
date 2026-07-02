-- Convert tenant_id from UUID (FK to local tenants table) to TEXT
-- so it can hold UnifiedVoice auth tenant IDs like "tenant_637acf62-188e-4699-9"

-- Drop FK constraints first
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_tenant_id_fkey;
ALTER TABLE agents DROP CONSTRAINT IF EXISTS agents_tenant_id_fkey;
ALTER TABLE sip_trunks DROP CONSTRAINT IF EXISTS sip_trunks_tenant_id_fkey;
ALTER TABLE did_routes DROP CONSTRAINT IF EXISTS did_routes_tenant_id_fkey;
ALTER TABLE calls DROP CONSTRAINT IF EXISTS calls_tenant_id_fkey;
ALTER TABLE call_recordings DROP CONSTRAINT IF EXISTS call_recordings_tenant_id_fkey;
ALTER TABLE webhooks DROP CONSTRAINT IF EXISTS webhooks_tenant_id_fkey;
ALTER TABLE ivr_flows DROP CONSTRAINT IF EXISTS ivr_flows_tenant_id_fkey;

-- Convert UUID columns to TEXT
ALTER TABLE users ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE agents ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE sip_trunks ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE did_routes ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE calls ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE call_recordings ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE webhooks ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;
ALTER TABLE ivr_flows ALTER COLUMN tenant_id TYPE TEXT USING tenant_id::text;

-- Add tenant_id to tables that were missing it
ALTER TABLE sip_trunk_acl ADD COLUMN IF NOT EXISTS tenant_id TEXT;
ALTER TABLE sip_security_log ADD COLUMN IF NOT EXISTS tenant_id TEXT;

-- Indexes for new tenant_id columns
CREATE INDEX IF NOT EXISTS idx_sip_trunk_acl_tenant ON sip_trunk_acl(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sip_security_log_tenant ON sip_security_log(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sip_trunks_tenant ON sip_trunks(tenant_id);
CREATE INDEX IF NOT EXISTS idx_did_routes_tenant ON did_routes(tenant_id);
